// Package sensor stores and queries sensor readings in MySQL.
package sensor

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"
)

// Reading is one measurement row from the sensoru_dati table.
type Reading struct {
	ID     int64     `json:"id"`
	Sensor string    `json:"sensora_nosaukums"`
	Value  float64   `json:"merijums"`
	Time   time.Time `json:"datums"`
}

// Store reads and writes sensor readings.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Migrate creates the sensoru_dati table if it does not exist yet.
func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS sensoru_dati (
			id                INT AUTO_INCREMENT PRIMARY KEY,
			sensora_nosaukums VARCHAR(255) NOT NULL,
			merijums          DOUBLE       NOT NULL,
			datums            TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_datums (datums)
		)`)
	if err != nil {
		return fmt.Errorf("create table sensoru_dati: %w", err)
	}
	return nil
}

// Insert stores one row per sensor (e.g. {"light": 410.05, "temperature": 21.57})
// in a single transaction and returns the number of rows inserted.
func (s *Store) Insert(ctx context.Context, data map[string]float64) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback() // no-op after a successful Commit

	// The timestamp comes from the app's clock, not MySQL's CURRENT_TIMESTAMP:
	// the shared class DB server's clock has been observed to be days off.
	now := time.Now().UTC().Truncate(time.Second)

	stmt, err := tx.PrepareContext(ctx,
		"INSERT INTO sensoru_dati (sensora_nosaukums, merijums, datums) VALUES (?, ?, ?)")
	if err != nil {
		return 0, fmt.Errorf("prepare insert: %w", err)
	}
	defer stmt.Close()

	// Sorted for deterministic insert order.
	names := make([]string, 0, len(data))
	for name := range data {
		names = append(names, name)
	}
	sort.Strings(names)

	var n int64
	for _, name := range names {
		if _, err := stmt.ExecContext(ctx, name, data[name], now); err != nil {
			return 0, fmt.Errorf("insert %q: %w", name, err)
		}
		n++
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return n, nil
}

// Between returns all readings with from <= datums <= to, oldest first.
func (s *Store) Between(ctx context.Context, from, to time.Time) ([]Reading, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, sensora_nosaukums, merijums, datums
		FROM sensoru_dati
		WHERE datums BETWEEN ? AND ?
		ORDER BY datums, id`, from, to)
	if err != nil {
		return nil, fmt.Errorf("query readings: %w", err)
	}
	defer rows.Close()

	readings := []Reading{}
	for rows.Next() {
		var r Reading
		if err := rows.Scan(&r.ID, &r.Sensor, &r.Value, &r.Time); err != nil {
			return nil, fmt.Errorf("scan reading: %w", err)
		}
		readings = append(readings, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate readings: %w", err)
	}
	return readings, nil
}
