// sleigh-delivery estimates delivery cost and arrival date per country.
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const dateFormat = "2006-01-02"

type zone struct {
	costCents int
	days      int
}

var zones = map[string]zone{
	"FI": {costCents: 500, days: 1},
	"DE": {costCents: 900, days: 3},
	"GB": {costCents: 1200, days: 4},
	"US": {costCents: 2500, days: 7},
}

type estimate struct {
	Country                string `json:"country"`
	CostCents              int    `json:"costCents"`
	ArrivalDate            string `json:"arrivalDate"`
	ArrivesBeforeChristmas bool   `json:"arrivesBeforeChristmas"`
}

func newEstimate(country string, z zone, shipDate time.Time) estimate {
	arrival := shipDate.AddDate(0, 0, z.days)
	christmas := time.Date(shipDate.Year(), time.December, 25, 0, 0, 0, 0, time.UTC)
	return estimate{
		Country:                country,
		CostCents:              z.costCents,
		ArrivalDate:            arrival.Format(dateFormat),
		ArrivesBeforeChristmas: arrival.Before(christmas),
	}
}

func handleEstimate(w http.ResponseWriter, r *http.Request) {
	country := strings.ToUpper(r.URL.Query().Get("country"))
	z, ok := zones[country]
	if !ok {
		reply(w, http.StatusBadRequest, map[string]string{"error": "country must be one of: FI, DE, GB, US"})
		return
	}

	shipDate := time.Now().UTC().Truncate(24 * time.Hour)
	if value := r.URL.Query().Get("shipDate"); value != "" {
		parsed, err := time.Parse(dateFormat, value)
		if err != nil {
			reply(w, http.StatusBadRequest, map[string]string{"error": "shipDate must be YYYY-MM-DD"})
			return
		}
		shipDate = parsed
	}

	reply(w, http.StatusOK, newEstimate(country, z, shipDate))
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, map[string]string{"status": "ok"})
}

func reply(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write response: %v", err)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /estimate", handleEstimate)
	server := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	go func() {
		log.Printf("sleigh-delivery listening on port %s", port)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
