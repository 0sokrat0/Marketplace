package logger

import (
	"log/slog"
	"os"
)

type Interface interface {
	Info(message string, args ...any)
	Error(err error, message string)
	Fatal(err error)
}

type Logger struct {
	log *slog.Logger
}

func New() *Logger {
	return &Logger{log: slog.New(slog.NewTextHandler(os.Stderr, nil))}
}

func (l *Logger) Info(message string, args ...any) {
	l.log.Info(message, args...)
}

func (l *Logger) Error(err error, message string) {
	l.log.Error(message, "error", err)
}

func (l *Logger) Fatal(err error) {
	l.log.Error("fatal", "error", err)
	os.Exit(1)
}
