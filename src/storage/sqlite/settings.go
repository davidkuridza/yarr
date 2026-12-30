package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"

	"github.com/davidkuridza/yarr/src/storage/model"
)

func (s *SQLiteStorage) GetSettings() model.Settings {
	result := model.SettingsDefault()
	rows, err := s.db.QueryContext(context.Background(), `select key, val from settings;`)
	if err != nil {
		slog.Error("get settings: query", "error", err)
		return result
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var key string
		var val []byte
		if err := rows.Scan(&key, &val); err != nil {
			slog.Error("get settings: scan", "error", err)
			continue
		}
		if err := result.Set(key, val); err != nil {
			slog.Warn("get settings: invalid value", "key", key, "error", err)
		}
	}
	if err := rows.Err(); err != nil {
		slog.Error("get settings: rows", "error", err)
	}
	return result
}

func (s *SQLiteStorage) UpdateSettings(params model.UpdateSettingsParams) bool {
	var values map[string]json.RawMessage
	data, err := json.Marshal(params)
	if err == nil {
		err = json.Unmarshal(data, &values)
	}
	if err != nil {
		slog.Error("update settings: encode", "error", err)
		return false
	}

	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		slog.Error("update settings: begin", "error", err)
		return false
	}
	defer func() { _ = tx.Rollback() }()

	for key, val := range values {
		if string(val) == "null" {
			continue
		}
		_, err = tx.ExecContext(context.Background(), `
			insert into settings (key, val) values (:key, :val)
			on conflict (key) do update set val=:val`,
			sql.Named("key", key),
			sql.Named("val", []byte(val)),
		)
		if err != nil {
			slog.Error("update settings: exec", "key", key, "error", err)
			return false
		}
	}

	if err := tx.Commit(); err != nil {
		slog.Error("update settings: commit", "error", err)
		return false
	}
	return true
}
