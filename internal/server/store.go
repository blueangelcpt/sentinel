package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// migrations run in order, once each. Never edit one that has shipped.
var migrations = []string{`
CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE users (name TEXT PRIMARY KEY, hash TEXT NOT NULL, created INTEGER NOT NULL);
CREATE TABLE sessions (hash TEXT PRIMARY KEY, user TEXT NOT NULL, expires INTEGER NOT NULL);
CREATE TABLE machines (
	id TEXT PRIMARY KEY, token_hash TEXT NOT NULL, created INTEGER NOT NULL, last_seen INTEGER,
	inventory TEXT NOT NULL DEFAULT '{}', overrides TEXT NOT NULL DEFAULT '{}', last_values TEXT NOT NULL DEFAULT '{}');
CREATE TABLE revoked (id TEXT PRIMARY KEY, at INTEGER NOT NULL);
CREATE TABLE series (id INTEGER PRIMARY KEY, machine TEXT NOT NULL, key TEXT NOT NULL, UNIQUE (machine, key));
CREATE TABLE history (
	tier INTEGER NOT NULL, series INTEGER NOT NULL, t INTEGER NOT NULL,
	min REAL NOT NULL, max REAL NOT NULL, sum REAL NOT NULL, n INTEGER NOT NULL,
	PRIMARY KEY (tier, series, t)) WITHOUT ROWID;
CREATE TABLE alerts (id TEXT PRIMARY KEY, machine TEXT NOT NULL, last_at INTEGER NOT NULL, body TEXT NOT NULL);
CREATE TABLE events (id INTEGER PRIMARY KEY, at INTEGER NOT NULL, machine TEXT, body TEXT NOT NULL);
CREATE INDEX events_at ON events (at);
CREATE TABLE audit (id INTEGER PRIMARY KEY, at INTEGER NOT NULL, user TEXT NOT NULL, action TEXT NOT NULL, detail TEXT NOT NULL);
`}

type store struct{ *sql.DB }

func openStore(dir string) (*store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	p := filepath.Join(dir, "sentinel.db")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()
	db, err := sql.Open("sqlite", "file:"+p+"?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	s := &store{db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *store) migrate() error {
	var v int
	if err := s.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v > len(migrations) {
		return fmt.Errorf("the database is version %d, newer than this server understands (%d)", v, len(migrations))
	}
	for ; v < len(migrations); v++ {
		tx, err := s.Begin()
		if err != nil {
			return err
		}
		if _, err = tx.Exec(migrations[v]); err == nil {
			_, err = tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", v+1))
		}
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", v+1, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// setting loads a JSON value into out and reports whether it existed.
func (s *store) setting(key string, out any) (bool, error) {
	var v string
	err := s.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal([]byte(v), out)
}

func (s *store) saveSetting(key string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = s.Exec("INSERT INTO settings VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value", key, string(b))
	return err
}

func (s *store) audit(user, action, detail string) {
	s.Exec("INSERT INTO audit (at, user, action, detail) VALUES (?, ?, ?, ?)", time.Now().UnixMilli(), user, action, detail)
}
