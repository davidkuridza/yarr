package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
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
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		slog.Error("update settings: begin", "error", err)
		return false
	}
	defer func() { _ = tx.Rollback() }()

	update := func(key string, val any) error {
		valEncoded, err := json.Marshal(val)
		if err != nil {
			return fmt.Errorf("update settings: marshal: %w", err)
		}
		_, err = tx.ExecContext(context.Background(), `
			insert into settings (key, val) values (:key, :val)
			on conflict (key) do update set val=:val`,
			sql.Named("key", key),
			sql.Named("val", valEncoded),
		)
		if err != nil {
			return fmt.Errorf("update settings: exec: %w", err)
		}
		return nil
	}

	var errs []error
	if params.Filter != nil {
		errs = append(errs, update("filter", *params.Filter))
	}
	if params.Feed != nil {
		errs = append(errs, update("feed", *params.Feed))
	}
	if params.FeedListWidth != nil {
		errs = append(errs, update("feed_list_width", *params.FeedListWidth))
	}
	if params.ItemListWidth != nil {
		errs = append(errs, update("item_list_width", *params.ItemListWidth))
	}
	if params.SortNewestFirst != nil {
		errs = append(errs, update("sort_newest_first", *params.SortNewestFirst))
	}
	if params.ThemeName != nil {
		errs = append(errs, update("theme_name", *params.ThemeName))
	}
	if params.ThemeFont != nil {
		errs = append(errs, update("theme_font", *params.ThemeFont))
	}
	if params.ThemeSize != nil {
		errs = append(errs, update("theme_size", *params.ThemeSize))
	}
	if params.RefreshRate != nil {
		errs = append(errs, update("refresh_rate", *params.RefreshRate))
	}
	if params.Language != nil {
		errs = append(errs, update("language", *params.Language))
	}
	if params.Layout != nil {
		errs = append(errs, update("layout", *params.Layout))
	}

	for _, err := range errs {
		if err != nil {
			slog.Error("update settings", "error", err)
			return false
		}
	}

	if err := tx.Commit(); err != nil {
		slog.Error("update settings: commit", "error", err)
		return false
	}
	return true
}
