package logger

import (
	"log"
	"os"
)

type Logger struct {
	base *log.Logger
}

func New() *Logger {
	return &Logger{base: log.New(os.Stdout, "", log.LstdFlags|log.LUTC)}
}

func (l *Logger) Infof(format string, args ...any) {
	l.base.Printf("INFO: "+format, args...)
}

func (l *Logger) Errorf(format string, args ...any) {
	l.base.Printf("ERROR: "+format, args...)
}