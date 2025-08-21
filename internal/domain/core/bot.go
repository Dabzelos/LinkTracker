package core

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	tgApi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	myErr "LinkTracker/internal/domain/error"
	"LinkTracker/internal/domain/schemas"
	"LinkTracker/internal/infrastructure/clients"
	"LinkTracker/internal/infrastructure/server"
	"LinkTracker/pkg/urltools"
)

// Bot - структура для Telegram-бота.
type Bot struct {
	api      *tgApi.BotAPI
	server   *server.BotServer
	client   clients.ScrapperAPIClient
	logger   *slog.Logger
	userData map[int64]*UserData
}

type UserState int

const (
	StateWaitingForLink = iota
	StateWaitingForTags
	StateWaitingForFilters
)

type UserData struct {
	State   UserState
	Link    string
	Tags    []string
	Filters []string
}

func NewBot(token, scrapperServerURL, botServerURL string, logger *slog.Logger) (*Bot, error) {
	botAPI, err := tgApi.NewBotAPI(token)
	if err != nil {
		return nil, myErr.ErrFailedToCreateBotAPI{}
	}

	bot := &Bot{
		api:      botAPI,
		logger:   logger,
		client:   clients.NewScrapperClient("http://" + scrapperServerURL),
		userData: make(map[int64]*UserData),
	}

	bot.server = server.NewBotServer(botServerURL, logger, bot)

	return bot, nil
}

func (b *Bot) Start() {
	err := b.SetMyCommands()
	if err != nil {
		b.logger.Error("Failed to register commands", "error", err)
	} else {
		b.logger.Info("Commands registered successfully")
	}

	go func() {
		if err := b.server.Start(); err != nil {
			b.logger.Error("Failed to start server", "error", err)
		}
	}()

	updateConfig := tgApi.NewUpdate(0)
	updateConfig.Timeout = 60
	updates := b.api.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		b.handleMessageUpdate(update.Message)
	}
}

type Command = string

const (
	Start   Command = "start"
	Help    Command = "help"
	Track   Command = "track"
	UnTrack Command = "untrack"
	List    Command = "list"
)

type CommandDescription = string

const (
	StartDescription   CommandDescription = "Запустить бота"
	HelpDescription    CommandDescription = "Список команд"
	TrackDescription   CommandDescription = "Добавить ссылку для отслеживания"
	UnTrackDescription CommandDescription = "Удалить ссылку из отслеживаемых"
	ListDescription    CommandDescription = "Список отслеживаемых ссылок"
)

type BotCommand struct {
	Command     CommandDescription `json:"command"`
	Description string             `json:"description"`
}

var commands = []BotCommand{
	{Command: Start, Description: StartDescription},
	{Command: Help, Description: HelpDescription},
	{Command: Track, Description: TrackDescription},
	{Command: UnTrack, Description: UnTrackDescription},
	{Command: List, Description: ListDescription},
}

// SetMyCommands регистрирует команды бота.
func (b *Bot) SetMyCommands() error {
	tgCommands := make([]tgApi.BotCommand, len(commands))
	for i, cmd := range commands {
		tgCommands[i] = tgApi.BotCommand{
			Command:     cmd.Command,
			Description: cmd.Description,
		}
	}

	config := tgApi.NewSetMyCommands(tgCommands...)

	_, err := b.api.Request(config)
	if err != nil {
		b.logger.Error("Failed failed to set commands", "error", err)

		return fmt.Errorf("failed to set commands")
	}

	return nil
}

// handleMessageUpdate обрабатывает входящие сообщения.
func (b *Bot) handleMessageUpdate(msg *tgApi.Message) {
	chatID := msg.Chat.ID
	b.logger.Info("Received message", "chatID", chatID, "text", msg.Text)

	if msg.IsCommand() {
		if _, exists := b.userData[chatID]; exists {
			delete(b.userData, chatID)
			b.SendMessage(chatID, "Текущая операция отменена.")
		}

		switch msg.Command() {
		case Start:
			b.handleStartCommand(chatID)
		case Help:
			b.handleHelpCommand(chatID)
		case Track:
			b.handleTrackCommand(chatID, msg.CommandArguments())
		case UnTrack:
			b.handleUnTrackCommand(chatID, msg.CommandArguments())
		case List:
			b.handleListCommand(chatID)
		default:
			b.SendMessage(chatID, "Неизвестная команда. Используйте /help.")
		}

		return
	}

	if data, exists := b.userData[chatID]; exists {
		switch data.State {
		case StateWaitingForLink:
			b.handleLinkInput(chatID, msg.Text)
		case StateWaitingForTags:
			b.handleTagsInput(chatID, msg.Text)
		case StateWaitingForFilters:
			b.handleFiltersInput(chatID, msg.Text)
		}

		return
	}

	b.SendMessage(chatID, "Используйте команды из меню (/help).")
}

func (b *Bot) handleTrackCommand(chatID int64, link string) {
	delete(b.userData, chatID)

	if link != "" {
		b.userData[chatID] = &UserData{
			State: StateWaitingForTags,
			Link:  link,
		}
		b.SendMessage(chatID, "Введите теги (опционально, через пробел, если не хотите введите \"skip\"):")

		return
	}

	b.userData[chatID] = &UserData{
		State: StateWaitingForLink,
	}

	b.SendMessage(chatID, "Введите ссылку для отслеживания:")
}

func (b *Bot) handleLinkInput(chatID int64, link string) {
	if err := urltools.IsURL(link); err != nil {
		b.SendMessage(chatID, "Ошибка: ваша ссылка не валидна, попробуйте еще раз")
		return
	}

	b.userData[chatID].Link = link
	b.userData[chatID].State = StateWaitingForTags
	b.SendMessage(chatID, "Введите теги  через пробел (опционально, если не хотите введите \"skip\"):")
}

func (b *Bot) handleTagsInput(chatID int64, tagsInput string) {
	data := b.userData[chatID]
	if tagsInput != "skip" {
		data.Tags = strings.Fields(tagsInput)
	}

	data.State = StateWaitingForFilters

	b.SendMessage(chatID, "Настройте фильтры  через пробел (опционально, если не хотите введите \"skip\"):")
}

func (b *Bot) handleFiltersInput(chatID int64, filtersInput string) {
	data := b.userData[chatID]
	if filtersInput != "skip" {
		data.Filters = strings.Fields(filtersInput)
	}

	req := schemas.AddLinkRequest{
		Link:    data.Link,
		Tags:    data.Tags,
		Filters: data.Filters,
	}

	_, err := b.client.AddLink(chatID, req)
	if err != nil {
		b.logger.Error("Failed to add link", "chatID", chatID, "error", err)

		if errors.Is(err, myErr.DuplicateLink{}) {
			b.SendMessage(chatID, "Вы уже отслеживаете эту ссылку")
		} else {
			b.SendMessage(chatID, "Ошибка добавления ссылки")
		}

		delete(b.userData, chatID)
	}

	b.SendMessage(chatID, "Ссылка успешно добавлена.")

	delete(b.userData, chatID)
}

// handleStartCommand обрабатывает команду /start.
func (b *Bot) handleStartCommand(chatID int64) {
	err := b.client.RegisterChat(chatID)
	if err != nil {
		b.logger.Error("Failed to register chat", "error", err)
		b.SendMessage(chatID, "Ошибка регистрации, попробуйте позже")

		return
	}

	b.SendMessage(chatID, "Добро пожаловать! Используйте /help для списка команд.")
}

// handleHelpCommand обрабатывает команду /help.
func (b *Bot) handleHelpCommand(chatID int64) {
	helpText := fmt.Sprintf(`Доступные команды:
/%s - %s
/%s - %s
/%s <ссылка> - %s
/%s <ссылка> - %s
/%s - %s`, Start, StartDescription, Help, HelpDescription, Track, TrackDescription, UnTrack, UnTrackDescription, List, ListDescription)
	b.SendMessage(chatID, helpText)
}

// handleUnTrackCommand обрабатывает команду /untrack.
func (b *Bot) handleUnTrackCommand(chatID int64, link string) {
	if link == "" {
		b.SendMessage(chatID, "Укажите ссылку после команды /untrack.")
		return
	}

	err := b.client.DeleteLink(chatID, schemas.RemoveLinkRequest{Link: link})
	if err != nil {
		b.logger.Error("Failed to delete link", "error", err)

		if errors.Is(err, myErr.ErrLinkNotFound{}) {
			b.SendMessage(chatID, "Такой ссылки нет в списке отслеживаемых")
		}

		b.SendMessage(chatID, "Ошибка удаления ссылки")

		return
	}

	b.SendMessage(chatID, "Ссылка успешно удалена.")
}

// handleListCommand обрабатывает команду /list.
func (b *Bot) handleListCommand(chatID int64) {
	links, err := b.client.GetAllLinks(chatID)
	if err != nil {
		b.logger.Error("Failed to list links", "error", err)
		b.SendMessage(chatID, "Ошибка получения списка ссылок")

		return
	}

	if len(links.Links) == 0 {
		b.SendMessage(chatID, "Список ссылок пуст.")
		return
	}

	var message bytes.Buffer

	message.WriteString("Ваши ссылки:\n")

	for i, link := range links.Links {
		message.WriteString(fmt.Sprintf("%d. %s\n", i+1, link.Link))
	}

	b.SendMessage(chatID, message.String())
}

func (b *Bot) HandleLinksUpdate(update *schemas.LinkUpdateResponse) {
	message := fmt.Sprintf(
		"Обновление по ссылке: %s\n"+
			"Тип обновления: %s\n"+
			"Заголовок: %s\n"+
			"Пользователь: %s\n"+
			"Время создания: %s\n"+
			"Превью: %s\n"+
			"Описание: %s",
		update.URL,
		update.UpdateType,
		update.Title,
		update.Username,
		update.CreatedAt.Format("2006-01-02 15:04:05"),
		update.Preview,
		update.Description,
	)

	for _, chatID := range update.TgChatIDs {
		b.SendMessage(chatID, message)
	}
}

// SendMessage отправляет сообщение в Telegram.
func (b *Bot) SendMessage(chatID int64, text string) {
	msg := tgApi.NewMessage(chatID, text)

	_, err := b.api.Send(msg)
	if err != nil {
		b.logger.Error("Failed to send message", "error", err)
	}
}
