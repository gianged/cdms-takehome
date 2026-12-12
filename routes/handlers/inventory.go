package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"

	"github.com/gianged/cdms-takehome/routes/handlers/shared"
	"github.com/gianged/cdms-takehome/services"
)

const (
	maxFileSize    = 100 * 1024 * 1024
	maxRequestSize = maxFileSize + 1024*1024
)

func ListItems(service *services.ItemService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := service.ListItems(r.Context())
		if err != nil {
			log.Printf("List item: %v", err)
			http.Error(w, "Could not list items", http.StatusInternalServerError)
			return
		}

		writeJson(w, items)
	}
}

func Upload(service *services.ItemService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" {
			http.Error(w, "Wrong format!", http.StatusUnsupportedMediaType)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxFileSize)

		file, header, err := r.FormFile("file")
		if err != nil {
			if _, isTooBig := errors.AsType[*http.MaxBytesError](err); isTooBig {
				message := fmt.Sprintf("Request exceeded limit %d", maxRequestSize)
				http.Error(w, message, http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "Expected a file upload", http.StatusBadRequest)
			return
		}
		defer file.Close()

		if header.Size >= maxFileSize {
			message := fmt.Sprintf("File size exceeded limit %d", maxFileSize)
			http.Error(w, message, http.StatusRequestEntityTooLarge)
			return
		}

		rows, err := shared.ParseWorkbook(file)
		if err != nil {
			log.Printf("Parsing workbook: %v", err)
			http.Error(w, "Invalid inventory workbook", http.StatusBadRequest)
			return
		}

		count, err := service.ImportItems(r.Context(), rows)
		if err != nil {
			log.Printf("Importing items: %v", err)
			http.Error(w, "Could not import items", http.StatusInternalServerError)
			return
		}

		writeJson(w, map[string]int64{"rows": count})
	}
}

func writeJson(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("Write JSON failed: %v", err)
	}
}
