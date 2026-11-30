// Package api contains the HTTP handlers for the sensor server.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"test1_final_V2/internal/sensor"
)

// Store is the storage the handlers need; *sensor.Store implements it.
type Store interface {
	Insert(ctx context.Context, data map[string]float64) (int64, error)
	Between(ctx context.Context, from, to time.Time) ([]sensor.Reading, error)
}

// Accepted formats for datums_no / datums_lidz, e.g. "2026-11-06 11:22:00".
var timeLayouts = []string{
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02T15:04",
	"2006-01-02",
}

const maxBodyBytes = 1 << 20 // 1 MiB

type Server struct {
	store Store
}

func NewServer(store Store) *Server {
	return &Server{store: store}
}

// Routes returns the HTTP handler with all endpoints registered.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sensor/data", s.handleSensorData)
	mux.HandleFunc("GET /filter/data", s.handleFilterData)
	return mux
}

// handleSensorData stores a JSON object of sensor name -> value,
// e.g. {"light": 410.05, "temperature": 21.57, "humidity": 99.99}.
func (s *Server) handleSensorData(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var data map[string]float64
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: expected an object of sensor name -> number")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, "no sensor data")
		return
	}

	n, err := s.store.Insert(r.Context(), data)
	if err != nil {
		log.Printf("insert sensor data: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save sensor data")
		return
	}
	log.Printf("%d records inserted: %v", n, data)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "success",
		"received": data,
	})
}

// handleFilterData returns readings between datums_no and datums_lidz (inclusive),
// e.g. /filter/data?datums_no=2026-11-06%2011:22:00&datums_lidz=2026-11-10%2011:22:00
func (s *Server) handleFilterData(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from, err := parseTime(q.Get("datums_no"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "datums_no: "+err.Error())
		return
	}
	to, err := parseTime(q.Get("datums_lidz"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "datums_lidz: "+err.Error())
		return
	}
	if to.Before(from) {
		writeError(w, http.StatusBadRequest, "datums_lidz must not be before datums_no")
		return
	}

	readings, err := s.store.Between(r.Context(), from, to)
	if err != nil {
		log.Printf("filter sensor data: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to load sensor data")
		return
	}
	writeJSON(w, http.StatusOK, readings)
}

func parseTime(v string) (time.Time, error) {
	if v == "" {
		return time.Time{}, errors.New("missing value, expected e.g. 2026-11-06 11:22:00")
	}
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, v); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("invalid date " + `"` + v + `"` + ", expected e.g. 2026-11-06 11:22:00")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"status": "error", "error": msg})
}
