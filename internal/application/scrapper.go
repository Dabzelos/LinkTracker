package application

import (
	"log/slog"
	"sync"
	"time"

	"github.com/go-co-op/gocron"
	"github.com/jackc/pgx/v5/pgxpool"

	"LinkTracker/internal/domain/core"
	"LinkTracker/internal/domain/repository/sql"
)

// ScrapperApp - основная структура приложения.
type ScrapperApp struct {
	Scrapper    *core.Scrapper
	Scheduler   *gocron.Scheduler
	Logger      *slog.Logger
	LinkUpdater *core.LinkUpdater
	numWorkers  int
	batchSize   uint64
}

func NewScrapperApplication(logger *slog.Logger, botServerURL,
	scrapperServerURL string, batchSize uint64, numWorkers int, pool *pgxpool.Pool) *ScrapperApp {
	repo := sql.NewRepo(pool)
	scr := core.NewScraper(botServerURL, scrapperServerURL, repo, logger)
	scheduler := gocron.NewScheduler(time.UTC)

	linkUpdater := core.NewLinkUpdater(botServerURL, repo, logger)

	return &ScrapperApp{
		Scrapper:    scr,
		Scheduler:   scheduler,
		Logger:      logger,
		LinkUpdater: linkUpdater,
		batchSize:   batchSize,
		numWorkers:  numWorkers,
	}
}

func (a *ScrapperApp) Start() {
	go func() {
		a.Scrapper.Start()
	}()

	_, err := a.Scheduler.Every(1).Hour().Do(a.processLinksBatch)
	if err != nil {
		a.Logger.Error("Error scheduling updates", "error", err)
		return
	}

	a.Scheduler.StartBlocking()
}

// ProcessLinksBatch обрабатывает ссылки в потоках батчами.
func (a *ScrapperApp) processLinksBatch() {
	offset := uint64(0)

	for {
		links, err := a.Scrapper.Server.Repository.GetAllLinks(offset, a.batchSize)
		if err != nil {
			a.Logger.Error("Ошибка при получении ссылок: %v", "error", err)
			return
		}

		if len(links) == 0 {
			a.Logger.Error("Обработка завершена. Ссылки не найдены.")
			break
		}

		chunkSize := (len(links) + a.numWorkers - 1) / a.numWorkers

		var wg sync.WaitGroup

		for i := 0; i < a.numWorkers; i++ {
			start := i * chunkSize
			end := start + chunkSize

			if end > len(links) {
				end = len(links)
			}

			if start >= end {
				break
			}

			wg.Add(1)

			go func(part []string) {
				defer wg.Done()

				for _, link := range part {
					if err := a.LinkUpdater.ProcessLinkUpdate(link); err != nil {
						a.Logger.Error("Ошибка при обработке обновления для ссылки", "url", link, "error", err)
					}
				}
			}(links[start:end])
		}

		wg.Wait()

		offset += a.batchSize
	}
}
