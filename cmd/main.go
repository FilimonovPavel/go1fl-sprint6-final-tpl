package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Настройки logger подсказаны ИИ
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC|log.Lshortfile)
	s := server.Create(logger)

	if err := s.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatalf("ошибка запуска сервера: %s\n", err.Error())
	}
}
