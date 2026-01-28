package utils

import (
	"log"
	"os"
)

// Logger is a simple wrapper around log.Logger
type Logger struct {
	*log.Logger
}

// NewLogger creates and returns a new Logger instance
func NewLogger(prefix string) *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, prefix+" ", log.LstdFlags),
	}
}

// Info logs an info message
func (l *Logger) Info(msg string) {
	l.Println("[INFO]", msg)
}

// Error logs an error message
func (l *Logger) Error(msg string) {
	l.Println("[ERROR]", msg)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string) {
	l.Println("[WARN]", msg)
}
