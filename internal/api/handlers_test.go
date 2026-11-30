package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"test1_final_V2/internal/sensor"
)

type fakeStore struct {
	inserted map[string]float64
	from, to time.Time
	readings []sensor.Reading
	err      error
}

func (f *fakeStore) Insert(_ context.Context, data map[string]float64) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.inserted = data
	return int64(len(data)), nil
}

func (f *fakeStore) Between(_ context.Context, from, to time.Time) ([]sensor.Reading, error) {
	f.from, f.to = from, to
	return f.readings, f.err
}

func do(t *testing.T, store Store, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	NewServer(store).Routes().ServeHTTP(rec, req)
	return rec
}

func TestSensorData(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		storeErr   error
		wantStatus int
	}{
		{"valid", `{"light": 410.05, "temperature": 21.57, "humidity": 99.99}`, nil, http.StatusOK},
		{"malformed json", `{"light":`, nil, http.StatusBadRequest},
		{"non-numeric value", `{"light": "bright"}`, nil, http.StatusBadRequest},
		{"empty object", `{}`, nil, http.StatusBadRequest},
		{"db error", `{"light": 1}`, errors.New("db down"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{err: tt.storeErr}
			rec := do(t, store, http.MethodPost, "/sensor/data", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantStatus == http.StatusOK && store.inserted["temperature"] != 21.57 {
				t.Errorf("inserted = %v, want temperature 21.57", store.inserted)
			}
		})
	}
}

func TestSensorDataWrongMethod(t *testing.T) {
	rec := do(t, &fakeStore{}, http.MethodGet, "/sensor/data", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestFilterData(t *testing.T) {
	ts := time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)
	store := &fakeStore{readings: []sensor.Reading{{ID: 1, Sensor: "light", Value: 410.05, Time: ts}}}

	rec := do(t, store, http.MethodGet,
		"/filter/data?datums_no=2026-11-06%2011:22:00&datums_lidz=2026-11-10T11:22:00", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", rec.Code, rec.Body)
	}
	wantFrom := time.Date(2026, 11, 6, 11, 22, 0, 0, time.UTC)
	wantTo := time.Date(2026, 11, 10, 11, 22, 0, 0, time.UTC)
	if !store.from.Equal(wantFrom) || !store.to.Equal(wantTo) {
		t.Errorf("range = %v..%v, want %v..%v", store.from, store.to, wantFrom, wantTo)
	}

	var got []sensor.Reading
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Sensor != "light" {
		t.Errorf("got %+v", got)
	}
}

func TestFilterDataEmptyIsArray(t *testing.T) {
	rec := do(t, &fakeStore{readings: []sensor.Reading{}}, http.MethodGet,
		"/filter/data?datums_no=2026-11-06&datums_lidz=2026-11-10", "")
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %q, want []", got)
	}
}

func TestFilterDataBadParams(t *testing.T) {
	for _, q := range []string{
		"",
		"?datums_no=2026-11-06",
		"?datums_no=yesterday&datums_lidz=2026-11-10",
		"?datums_no=2026-11-10&datums_lidz=2026-11-06",
	} {
		rec := do(t, &fakeStore{}, http.MethodGet, "/filter/data"+q, "")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: status = %d, want 400", q, rec.Code)
		}
	}
}
