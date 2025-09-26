package logger

import (
	"io"
	"log"
	"os"
	"sync"
)

// Logger represents a singleton logger instance
type Logger struct {
	*log.Logger
}

var (
	loggerInstance *Logger
	loggerOnce     sync.Once
)

// GetInstance returns the singleton logger instance
func GetInstance() *Logger {
	loggerOnce.Do(func() {
		loggerInstance = &Logger{
			Logger: log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile),
		}
	})
	return loggerInstance
}

// Info logs an info message
func (l *Logger) Info(v ...interface{}) {
	l.SetPrefix("[INFO] ")
	l.Println(v...)
}

// Error logs an error message
func (l *Logger) Error(v ...interface{}) {
	l.SetPrefix("[ERROR] ")
	l.Println(v...)
}

// Debug logs a debug message
func (l *Logger) Debug(v ...interface{}) {
	l.SetPrefix("[DEBUG] ")
	l.Println(v...)
}

// Warn logs a warning message
func (l *Logger) Warn(v ...interface{}) {
	l.SetPrefix("[WARN] ")
	l.Println(v...)
}

// SetOutput sets the output destination for the logger
func (l *Logger) SetOutput(w io.Writer) {
	l.Logger.SetOutput(w)
}

// Global helper functions
func Info(v ...interface{}) {
	GetInstance().Info(v...)
}

func Error(v ...interface{}) {
	GetInstance().Error(v...)
}

func Debug(v ...interface{}) {
	GetInstance().Debug(v...)
}

func Warn(v ...interface{}) {
	GetInstance().Warn(v...)
}
