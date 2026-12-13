package routes

import (
	"net/http"

	"github.com/gianged/cdms-takehome/routes/handlers"
	"github.com/gianged/cdms-takehome/services"
)

func Router(service *services.ItemService) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", handlers.ListItems(service))

	upload := handlers.Upload(service)
	mux.HandleFunc("POST /upload", upload)
	mux.HandleFunc("POST /webhooks/upload", upload)

	mux.HandleFunc("POST /dev/seed", handlers.SeedItems(service))

	return mux
}
