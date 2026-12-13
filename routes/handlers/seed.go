package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/gianged/cdms-takehome/repositories"
	"github.com/gianged/cdms-takehome/services"
)

const maxSeed = 1_000

func SeedItems(service *services.ItemService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		amount, err := strconv.Atoi(r.URL.Query().Get("amount"))
		if err != nil || amount < 1 {
			http.Error(w, "Amount input cannot be < 1", http.StatusBadRequest)
			return
		}
		var warn string
		if amount > maxSeed {
			warn = fmt.Sprintf("Request cap at %d", maxSeed)
			log.Print(warn)
			amount = maxSeed
		}

		rows := make([]services.ImportRow, amount)
		for i := range rows {
			rows[i] = services.ImportRow{
				ItemId: fmt.Sprintf("SEED-%d", gofakeit.Uint64()),
				Fields: repositories.ItemFields{
					Name:        gofakeit.ProductName(),
					Description: gofakeit.ProductDescription(),
					Quantity:    int32(gofakeit.Number(0, 500)),
				},
			}
		}

		count, err := service.ImportItems(r.Context(), rows)
		if err != nil {
			log.Printf("Failed: %v", err)
			http.Error(w, "Could not seed items", http.StatusInternalServerError)
			return
		}
		response := map[string]any{"rows": count}
		if warn != "" {
			response["warning"] = warn
		}

		writeJson(w, response)
	}
}
