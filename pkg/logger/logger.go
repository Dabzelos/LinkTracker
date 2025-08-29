package logger

import (
	"log/slog"
	"os"
)

type FileLogger struct {
	logger *slog.Logger
}

func NewLogger() *FileLogger {
	textHandler := slog.NewTextHandler(os.Stdout, nil)
	logger := slog.New(textHandler)

	return &FileLogger{logger: logger}
}

func (fl *FileLogger) Logger() *slog.Logger {
	return fl.logger
}
