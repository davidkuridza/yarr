package sqlite

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/mattn/go-sqlite3"

	"github.com/davidkuridza/yarr/src/content/htmlutil"
)

var registerDriver = sync.OnceFunc(func() {
	sql.Register("sqlite3_yarr", &sqlite3.SQLiteDriver{
		ConnectHook: func(conn *sqlite3.SQLiteConn) error {
			return conn.RegisterFunc("strip_html", htmlutil.ExtractText, true)
		},
	})
})

type SQLiteStorage struct {
	db *sql.DB
}

func New(path string) (*SQLiteStorage, error) {
	if pos := strings.IndexRune(path, '?'); pos == -1 {
		params := "_journal=WAL&_sync=NORMAL&_busy_timeout=5000&cache=shared&_txlock=immediate"
		log.Printf("opening db with params: %s", params)
		path = path + "?" + params
	}

	registerDriver()
	db, err := sql.Open("sqlite3_yarr", path)
	if err != nil {
		return nil, fmt.Errorf("new: %w", err)
	}

	if err = migrate(db); err != nil {
		return nil, err
	}
	return &SQLiteStorage{db: db}, nil
}

func (s *SQLiteStorage) Close() error {
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("close db: %w", err)
	}
	return nil
}
