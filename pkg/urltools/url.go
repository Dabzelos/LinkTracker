package urltools

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	myErr "LinkTracker/internal/domain/error"
)

// ExtractGitHubOwnerAndRepo извлекает владельца и название репозитория из URL.
func ExtractGitHubOwnerAndRepo(repoURL string) (owner, repo string, err error) {
	repoURL = strings.TrimPrefix(repoURL, "https://github.com/")
	repoURL = strings.TrimPrefix(repoURL, "http://github.com/")

	parts := strings.Split(repoURL, "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid GitHub URL: %s", repoURL)
	}

	return parts[0], parts[1], nil
}

// ExtractStackOverFlowQuestionID извлекает ID вопроса из URL.
func ExtractStackOverFlowQuestionID(questionURL string) (string, error) {
	re := regexp.MustCompile(`stackoverflow\.com/questions/(\d+)`)
	matches := re.FindStringSubmatch(questionURL)

	if len(matches) < 2 {
		return "", fmt.Errorf("invalid Stack Overflow URL: %s", questionURL)
	}

	return matches[1], nil
}

// IsURL проверяет является ли строка валидным URL.
func IsURL(link string) error {
	parsedURL, err := url.Parse(link)
	if err != nil {
		return myErr.ErrInvalidURL{}
	}

	if parsedURL.Scheme == "" || parsedURL.Host == "" {
		return myErr.ErrInvalidURL{}
	}

	resp, err := http.Get(parsedURL.String())
	if err != nil {
		return myErr.ErrCantOpenURL{}
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return myErr.ErrCantOpenURL{}
	}

	return nil
}

func IsGitHubLink(link string) bool {
	return strings.Contains(link, "github.com")
}

func IsStackOverflowLink(link string) bool {
	return strings.Contains(link, "stackoverflow.com/questions/")
}
