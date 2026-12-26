package storage

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"controlmark/internal/monitoring"
	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }
type Sample struct {
	Timestamp int64    `json:"timestamp"`
	CPU       *float64 `json:"cpuPercent"`
	Memory    *float64 `json:"memoryPercent"`
	Disk      *float64 `json:"diskPercent"`
}

func Open(path string) (*Store, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=5000; CREATE TABLE IF NOT EXISTS samples (timestamp INTEGER PRIMARY KEY, cpu REAL, memory REAL, disk REAL);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Save(v monitoring.Snapshot) error {
	if v.Timestamp <= 0 {
		return errors.New("invalid timestamp")
	}
	_, err := s.db.Exec(`INSERT OR REPLACE INTO samples(timestamp,cpu,memory,disk) VALUES(?,?,?,?)`, v.Timestamp, v.CPUPercent, v.MemoryPercent, v.DiskPercent)
	return err
}
func (s *Store) Prune(before time.Time) error {
	_, err := s.db.Exec(`DELETE FROM samples WHERE timestamp < ?`, before.Unix())
	return err
}
func (s *Store) History(since int64, limit int) ([]Sample, error) {
	if limit < 1 || limit > 10000 {
		return nil, errors.New("invalid limit")
	}
	rows, err := s.db.Query(`SELECT timestamp,cpu,memory,disk FROM samples WHERE timestamp>=? ORDER BY timestamp DESC LIMIT ?`, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Sample{}
	for rows.Next() {
		var v Sample
		if err := rows.Scan(&v.Timestamp, &v.CPU, &v.Memory, &v.Disk); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func Export(w io.Writer, format string, rows []Sample) error {
	switch format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	case "csv":
		c := csv.NewWriter(w)
		if err := c.Write([]string{"timestamp_utc", "cpu_percent", "memory_percent", "disk_percent"}); err != nil {
			return err
		}
		num := func(p *float64) string {
			if p == nil {
				return ""
			}
			return strconv.FormatFloat(*p, 'f', 3, 64)
		}
		for _, r := range rows {
			if err := c.Write([]string{time.Unix(r.Timestamp, 0).UTC().Format(time.RFC3339), num(r.CPU), num(r.Memory), num(r.Disk)}); err != nil {
				return err
			}
		}
		c.Flush()
		return c.Error()
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}
