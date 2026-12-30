package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/davidkuridza/yarr/src/storage/model"
)

func (s *SQLiteStorage) CreateFeed(params model.CreateFeedParams) *model.Feed {
	title := params.Title
	if title == "" {
		title = params.FeedLink
	}
	row := s.db.QueryRowContext(context.Background(), `
		insert into feeds (title, description, link, feed_link, folder_id)
		values (:title, :description, :link, :feed_link, :folder_id)
		on conflict (feed_link) do update set folder_id = coalesce(:folder_id, folder_id)
        returning id, folder_id`,
		sql.Named("title", title),
		sql.Named("description", params.Description),
		sql.Named("link", params.Link),
		sql.Named("feed_link", params.FeedLink),
		sql.Named("folder_id", params.FolderID),
	)

	var id int64
	var folderID *int64
	err := row.Scan(&id, &folderID)
	if err != nil {
		slog.Error("create feed", "error", err)
		return nil
	}
	return &model.Feed{
		Id:          id,
		Title:       title,
		Description: params.Description,
		Link:        params.Link,
		FeedLink:    params.FeedLink,
		FolderId:    folderID,
	}
}

func (s *SQLiteStorage) DeleteFeed(feedId int64) bool {
	result, err := s.db.ExecContext(context.Background(), `delete from feeds where id = :id`, sql.Named("id", feedId))
	if err != nil {
		slog.Error("delete feed: exec", "feed_id", feedId, "error", err)
		return false
	}
	nrows, err := result.RowsAffected()
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			slog.Error("delete feed: rows affected", "feed_id", feedId, "error", err)
		}
		return false
	}
	return nrows == 1
}

func (s *SQLiteStorage) UpdateFeed(feedId int64, params model.UpdateFeedParams) (bool, error) {
	_, err := s.db.ExecContext(context.Background(), `
		update feeds set
			title     = coalesce(:title, title),
			feed_link = coalesce(:feed_link, feed_link),
			folder_id = case when :update_folder_id then :folder_id else folder_id end,
			icon      = case when :update_icon then :icon else icon end
		where id = :id
	`,
		sql.Named("id", feedId),
		sql.Named("title", params.Title),
		sql.Named("feed_link", params.FeedLink),
		sql.Named("update_folder_id", params.FolderID.Set),
		sql.Named("folder_id", params.FolderID.Value),
		sql.Named("update_icon", params.Icon.Set),
		sql.Named("icon", params.Icon.Value),
	)
	if err != nil {
		slog.Error("update feed", "feed_id", feedId, "error", err)
		return false, fmt.Errorf("update feed: %w", err)
	}
	return true, nil
}

func (s *SQLiteStorage) ListFeeds() []model.Feed {
	result := make([]model.Feed, 0)
	rows, err := s.db.QueryContext(context.Background(), `
		select id, folder_id, title, description, link, feed_link, icon
		from feeds
		order by title collate nocase
	`)
	if err != nil {
		slog.Error("list feeds: query", "error", err)
		return result
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var f model.Feed
		err = rows.Scan(
			&f.Id,
			&f.FolderId,
			&f.Title,
			&f.Description,
			&f.Link,
			&f.FeedLink,
			&f.Icon,
		)
		if err != nil {
			slog.Error("list feeds: scan", "error", err)
			return result
		}
		result = append(result, f)
	}
	if err := rows.Err(); err != nil {
		slog.Error("list feeds: rows", "error", err)
	}
	return result
}

func (s *SQLiteStorage) GetFeed(id int64) *model.Feed {
	var f model.Feed
	err := s.db.QueryRowContext(context.Background(), `
		select
			id, folder_id, title, link, feed_link,
			icon
		from feeds where id = :id
	`, sql.Named("id", id)).Scan(
		&f.Id, &f.FolderId, &f.Title, &f.Link, &f.FeedLink,
		&f.Icon,
	)
	if err != nil {
		if err != sql.ErrNoRows {
			slog.Error("get feed", "feed_id", id, "error", err)
		}
		return nil
	}
	return &f
}
