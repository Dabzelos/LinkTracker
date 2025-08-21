package schemas

import "time"

type LinkData struct {
	Link    string   `json:"url"`
	Tags    []string `json:"tags"`
	Filters []string `json:"filters"`
}

type LinkResponse struct {
	ID   int64    `json:"id"`
	Link LinkData `json:"link"`
}

type AddLinkRequest struct {
	Link    string   `json:"url"`
	Tags    []string `json:"tags"`
	Filters []string `json:"filters"`
}

type RemoveLinkRequest struct {
	Link string `json:"url"`
}

type ListLinksResponse struct {
	Links []LinkData `json:"links"`
	Size  int32      `json:"size"`
}

type LinkUpdateResponse struct {
	ID          int64     `json:"id"`
	URL         string    `json:"url"`
	UpdateType  string    `json:"update_type"`
	Title       string    `json:"title"`
	Username    string    `json:"username"`
	CreatedAt   time.Time `json:"created"`
	Preview     string    `json:"preview"`
	Description string    `json:"description"`
	TgChatIDs   []int64   `json:"tgChatIds"`
}

type APIErrorResponse struct {
	Description      string   `json:"description"`
	Code             string   `json:"code"`
	ExceptionName    string   `json:"exceptionName"`
	ExceptionMessage string   `json:"exceptionMessage"`
	Stacktrace       []string `json:"stacktrace"`
}
