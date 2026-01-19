package logger

import (
	"log"
	"os"

	"github.com/sirupsen/logrus"
)

func NewLogger() *logrus.Logger {
	l := logrus.New()
	l.SetOutput(os.Stdout)
	if os.Getenv("LOG_TO_FILE") == "1" {
		file, err := os.OpenFile("/app_handler/logs/logs.log",
			os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err == nil {
			l.SetOutput(file)
		} else {
			log.Fatal("Failed to log to file, using default stderr")
		}
	}
	l.SetFormatter(&logrus.JSONFormatter{})
	l.SetLevel(logrus.InfoLevel)
	return l
}
