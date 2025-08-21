package error

type ErrInvalidBotToken struct{}

func (err ErrInvalidBotToken) Error() string {
	return "invalid bot token"
}

type ErrInvalidURL struct{}

func (e ErrInvalidURL) Error() string {
	return "Invalid URL"
}

type ErrNotOkHTTPAnswer struct{}

func (e ErrNotOkHTTPAnswer) Error() string {
	return "Not Ok HTTP Response"
}

type ErrCantOpenURL struct{}

func (e ErrCantOpenURL) Error() string {
	return "Can't open URL"
}

type ErrNotFound struct{}

func (e ErrNotFound) Error() string {
	return "Not Found"
}

type ErrFailedToDecodeResponse struct{}

func (e ErrFailedToDecodeResponse) Error() string {
	return "Failed to decode response"
}

type ErrFailedToCreateBotAPI struct {
}

func (e ErrFailedToCreateBotAPI) Error() string {
	return "Failed to create bot api"
}

type DuplicateLink struct{}

func (e DuplicateLink) Error() string {
	return "Duplicate link"
}

type ErrChatNotFound struct{}

func (e ErrChatNotFound) Error() string {
	return "Chat Not Found"
}

type ErrLinkNotFound struct{}

func (e ErrLinkNotFound) Error() string {
	return "Link Not Found"
}
