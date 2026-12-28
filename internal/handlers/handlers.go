package handlers

import (
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

type Handler struct {
	log *log.Logger
}

func New(l *log.Logger) *Handler {
	return &Handler{
		log: l,
	}
}

func (h *Handler) IndexPage(w http.ResponseWriter, r *http.Request) {
	curDir, err := os.Getwd()
	if err != nil {
		h.log.Printf("IndexPage: get directory: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	filePath := filepath.Join(curDir, "index.html")

	file, err := os.ReadFile(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			h.log.Printf("IndexPage: file not found: %v", err)
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			return
		}
		h.log.Printf("IndexPage: read file: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err = w.Write(file); err != nil {
		h.log.Printf("IndexPage: send file: %v", err)
	}
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		h.log.Printf("Upload: can't parse body: %v", err)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		h.log.Printf("Upload: get file from form: %v", err)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		h.log.Printf("Upload: read file: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	result, err := service.AutoConvert(string(data))
	if err != nil {
		h.log.Printf("Upload: convert file: %v", err)
		if errors.Is(err, service.ErrEmptyInput) {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	root, err := os.OpenRoot(".")
	if err != nil {
		h.log.Printf("Upload: open root directory: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer root.Close()

	newFileName := time.Now().UTC().Format("2006-01-02-15-04-05") + filepath.Ext(header.Filename)
	dst, err := root.Create(newFileName)
	if err != nil {
		h.log.Printf("Upload: create a file: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	_, err = dst.WriteString(result)
	if err != nil {
		h.log.Printf("Upload: write result to file: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err = w.Write([]byte(result)); err != nil {
		h.log.Printf("Upload: write response: %v", err)
	}
}
