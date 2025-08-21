package repository

import "LinkTracker/internal/domain/schemas"

type Repo interface {
	RegisterChat(id int64) error
	DeleteChat(id int64) error
	GetLinks(id int64) ([]schemas.LinkData, error)
	AddLink(id int64, link schemas.LinkData) error
	DeleteLink(id int64, linkURL string) (err error)
	GetAllLinks(limit, batch uint64) ([]string, error)
	GetChatIDsByLink(link string) ([]int64, error)
}
