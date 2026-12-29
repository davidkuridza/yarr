package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/davidkuridza/yarr/src/storage/model"
)

func (s *SQLiteStorage) CreateFolder(title string) *model.Folder {
	expanded := true
	row := s.db.QueryRowContext(context.Background(), `
		insert into folders (title, is_expanded) values (:title, :is_expanded)
		on conflict (title) do update set title = :title
        returning id`,
		sql.Named("title", title),
		sql.Named("is_expanded", expanded),
	)
	var id int64
	err := row.Scan(&id)
	if err != nil {
		slog.Error("create folder", "error", err)
		return nil
	}
	return &model.Folder{Id: id, Title: title, IsExpanded: expanded}
}

func (s *SQLiteStorage) DeleteFolder(folderId int64) bool {
	_, err := s.db.ExecContext(context.Background(), `delete from folders where id = :id`, sql.Named("id", folderId))
	if err != nil {
		slog.Error("delete folder", "folder_id", folderId, "error", err)
	}
	return err == nil
}

func (s *SQLiteStorage) UpdateFolder(folderId int64, params model.UpdateFolderParams) (bool, error) {
	_, err := s.db.ExecContext(context.Background(), `
		update folders set
			title       = coalesce(:title, title),
			is_expanded = coalesce(:is_expanded, is_expanded)
		where id = :id
	`,
		sql.Named("id", folderId),
		sql.Named("title", params.Title),
		sql.Named("is_expanded", params.IsExpanded),
	)
	if err != nil {
		slog.Error("update folder", "folder_id", folderId, "error", err)
		return false, fmt.Errorf("update folder: %w", err)
	}
	return true, nil
}

func (s *SQLiteStorage) ListFolders() []model.Folder {
	result := make([]model.Folder, 0)
	rows, err := s.db.QueryContext(context.Background(), `
		select id, title, is_expanded
		from folders
		order by title collate nocase
	`)
	if err != nil {
		slog.Error("list folders: query", "error", err)
		return result
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var f model.Folder
		err = rows.Scan(&f.Id, &f.Title, &f.IsExpanded)
		if err != nil {
			slog.Error("list folders: scan", "error", err)
			return result
		}
		result = append(result, f)
	}
	if err := rows.Err(); err != nil {
		slog.Error("list folders: rows", "error", err)
	}
	return result
}
