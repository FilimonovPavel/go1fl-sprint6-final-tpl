package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Log    *log.Logger
	Server http.Server
}

func Create(l *log.Logger) *Server {
	h := handlers.New(l)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.IndexPage)
	mux.HandleFunc("POST /upload", h.Upload)

	s := &Server{
		Log: l,
		Server: http.Server{
			Addr:         ":8080",
			Handler:      mux,
			ErrorLog:     l,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}

	return s
}
