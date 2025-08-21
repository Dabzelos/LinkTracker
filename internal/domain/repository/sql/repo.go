package sql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	myErr "LinkTracker/internal/domain/error"
	"LinkTracker/internal/domain/repository"
	"LinkTracker/internal/domain/schemas"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) repository.Repo {
	return &Repository{
		db: pool,
	}
}

func (r *Repository) RegisterChat(id int64) error {
	_, err := r.db.Exec(context.Background(), "INSERT INTO users (chat_id) VALUES ($1)", id)
	if err != nil {
		return err
	}

	return nil
}

// DeleteChat удаляет чат.
func (r *Repository) DeleteChat(id int64) error {
	_, err := r.db.Exec(context.Background(), "DELETE FROM users WHERE chat_id = $1", id)
	if err != nil {
		return err
	}

	return nil
}

// GetLinks возвращает ссылки для указанного чата.
func (r *Repository) GetLinks(id int64) ([]schemas.LinkData, error) {
	rows, err := r.db.Query(context.Background(), "SELECT link, tags, filters FROM links WHERE chat_id = $1", id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	links := make([]schemas.LinkData, 0)

	for rows.Next() {
		var link schemas.LinkData

		if err := rows.Scan(&link.Link, &link.Tags, &link.Filters); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return links, nil
}

// AddLink добавляет ссылку для указанного чата, вернет ошибку если дублируется.
func (r *Repository) AddLink(chatID int64, link schemas.LinkData) error {
	_, err := r.db.Exec(context.Background(), "INSERT INTO links (link, chat_id, tags, filters) VALUES ($1, $2, $3, $4)",
		link.Link, chatID, link.Tags, link.Filters)
	if err != nil {
		return err
	}

	return nil
}

// DeleteLink удаляет ссылку для указанного чата.
func (r *Repository) DeleteLink(chatID int64, link string) (err error) {
	res, err := r.db.Exec(context.Background(), "DELETE FROM links WHERE chat_id = $1 AND link = $2", chatID, link)
	if err != nil {
		return err
	}

	if rowsAffected := res.RowsAffected(); rowsAffected == 0 {
		return myErr.ErrLinkNotFound{}
	}

	return nil
}

// GetAllLinks возвращает все уникальные ссылки из хранилища.
func (r *Repository) GetAllLinks(limit, batch uint64) (allLinks []string, err error) {
	rows, err := r.db.Query(context.Background(), "SELECT DISTINCT link FROM links LIMIT $1 OFFSET $2", limit, batch)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var links []string

	for rows.Next() {
		var link string
		if err := rows.Scan(&link); err != nil {
			continue
		}

		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return links, nil
}

// GetChatIDsByLink возвращает все ID чатов, связанных с указанной ссылкой.
func (r *Repository) GetChatIDsByLink(linkURL string) (chatIDs []int64, err error) {
	rows, err := r.db.Query(context.Background(), "SELECT chat_id FROM links WHERE link = $1", linkURL)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var chatID int64
		if err := rows.Scan(&chatID); err != nil {
			return nil, fmt.Errorf("failed to scan chat_id: %w", err)
		}

		chatIDs = append(chatIDs, chatID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return chatIDs, nil
}
