package urltools_test

import (
	myErr "LinkTracker/internal/domain/error"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"LinkTracker/pkg/urltools"
)

func TestExtractStackOverFlowQuestionID(t *testing.T) {
	tests := []struct {
		name        string
		questionURL string
		expectedID  string
		expectedErr error
	}{
		{
			name:        "Valid Stack Overflow URL",
			questionURL: "https://stackoverflow.com/questions/12345/some-question",
			expectedID:  "12345",
			expectedErr: nil,
		},
		{
			name:        "Valid Stack Overflow URL with trailing slash",
			questionURL: "https://stackoverflow.com/questions/12345/",
			expectedID:  "12345",
			expectedErr: nil,
		},
		{
			name:        "Invalid Stack Overflow URL - missing ID",
			questionURL: "https://stackoverflow.com/questions/",
			expectedID:  "",
			expectedErr: fmt.Errorf("invalid Stack Overflow URL: https://stackoverflow.com/questions/"),
		},
		{
			name:        "Invalid Stack Overflow URL - empty",
			questionURL: "",
			expectedID:  "",
			expectedErr: fmt.Errorf("invalid Stack Overflow URL: "),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id, err := urltools.ExtractStackOverFlowQuestionID(tc.questionURL)

			if tc.expectedErr != nil {
				assert.Equal(t, tc.expectedErr.Error(), err.Error(), "Неверная ошибка")
			} else {
				assert.Nil(t, err, "Ошибка не ожидалась")
			}

			assert.Equal(t, tc.expectedID, id, "Неверный ID вопроса")
		})
	}
}

func TestExtractGitHubOwnerAndRepo(t *testing.T) {
	tests := []struct {
		name          string
		repoURL       string
		expectedOwner string
		expectedRepo  string
		expectedErr   error
	}{
		{
			name:          "Valid GitHub URL",
			repoURL:       "https://github.com/owner/repo",
			expectedOwner: "owner",
			expectedRepo:  "repo",
			expectedErr:   nil,
		},
		{
			name:          "Valid GitHub URL with trailing slash",
			repoURL:       "https://github.com/owner/repo/",
			expectedOwner: "owner",
			expectedRepo:  "repo",
			expectedErr:   nil,
		},
		{
			name:          "Invalid GitHub URL - missing parts",
			repoURL:       "https://github.com/owner",
			expectedOwner: "",
			expectedRepo:  "",
			expectedErr:   fmt.Errorf("invalid GitHub URL: owner"),
		},
		{
			name:          "Invalid GitHub URL - empty",
			repoURL:       "",
			expectedOwner: "",
			expectedRepo:  "",
			expectedErr:   fmt.Errorf("invalid GitHub URL: "),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			owner, repo, err := urltools.ExtractGitHubOwnerAndRepo(tc.repoURL)

			if tc.expectedErr != nil {
				assert.Equal(t, tc.expectedErr.Error(), err.Error(), "Неверная ошибка")
			} else {
				assert.Nil(t, err, "Ошибка не ожидалась")
			}

			assert.Equal(t, tc.expectedOwner, owner, "Неверный владелец")
			assert.Equal(t, tc.expectedRepo, repo, "Неверный репозиторий")
		})
	}
}

func TestIsURL(t *testing.T) {
	tests := []struct {
		name        string
		link        string
		expectedErr error
	}{
		{
			name:        "Valid URL",
			link:        "https://example.com",
			expectedErr: nil,
		},
		{
			name:        "Valid URL with path",
			link:        "https://www.tbank.ru/",
			expectedErr: nil,
		},
		{
			name:        "Valid URL with path",
			link:        "https://www.tbank.ru/finance/vygoda/",
			expectedErr: nil,
		},
		{
			name:        "Invalid URL - missing scheme",
			link:        "example.com",
			expectedErr: myErr.ErrInvalidURL{},
		},
		{
			name:        "Invalid URL - missing host",
			link:        "http://",
			expectedErr: myErr.ErrInvalidURL{},
		},
		{
			name:        "Invalid URL - malformed",
			link:        "://example.com",
			expectedErr: myErr.ErrInvalidURL{},
		},
		{
			name:        "Unreachable URL",
			link:        "https://unreachable.example.com",
			expectedErr: myErr.ErrCantOpenURL{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := urltools.IsURL(tc.link)

			if tc.expectedErr != nil {
				assert.IsType(t, tc.expectedErr, err, "Неверная ошибка")
			} else {
				assert.Nil(t, err, "Ошибка не ожидалась")
			}
		})
	}
}
