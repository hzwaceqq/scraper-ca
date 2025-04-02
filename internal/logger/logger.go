package logger

import (
	"log"
	"os"
	"sync"
)

type Logger struct {
	*log.Logger
	debugMode bool
}

var (
	instance *Logger
	once     sync.Once
)

func Init(debug bool) *Logger {
	once.Do(func() {
		instance = &Logger{
			Logger:    log.New(os.Stdout, "", log.LstdFlags|log.Lmsgprefix),
			debugMode: debug,
		}
	})
	return instance
}

func Infof(format string, v ...interface{}) {
	instance.Printf("[INFO]  "+format, v...)
}

func Errorf(format string, v ...interface{}) {
	instance.Printf("[ERROR] "+format, v...)
}

func Debugf(format string, v ...interface{}) {
	if instance.debugMode {
		instance.Printf("[DEBUG] "+format, v...)
	}
}

func Warnf(format string, v ...interface{}) {
	instance.Printf("[WARN]  "+format, v...)
}
