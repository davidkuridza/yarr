package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/davidkuridza/yarr/src/storage/model"
)

func (s *PostgresStorage) CreateFeed(params model.CreateFeedParams) *model.Feed {
	title := params.Title
	if title == "" {
		title = params.FeedLink
	}
	row := s.db.QueryRowContext(context.Background(), `
		insert into feeds (title, description, link, feed_link, folder_id)
		values ($1, $2, $3, $4, $5)
		on conflict (feed_link) do update set folder_id = $5
		returning id`,
		title,
		params.Description,
		params.Link,
		params.FeedLink,
		params.FolderID,
	)

	var id int64
	err := row.Scan(&id)
	if err != nil {
		log.Print(err)
		return nil
	}
	return &model.Feed{
		Id:          id,
		Title:       title,
		Description: params.Description,
		Link:        params.Link,
		FeedLink:    params.FeedLink,
		FolderId:    params.FolderID,
	}
}

func (s *PostgresStorage) DeleteFeed(feedId int64) bool {
	result, err := s.db.ExecContext(context.Background(), `delete from feeds where id = $1`, feedId)
	if err != nil {
		log.Print(err)
		return false
	}
	nrows, err := result.RowsAffected()
	if err != nil {
		log.Print(err)
		return false
	}
	return nrows == 1
}

func (s *PostgresStorage) UpdateFeed(feedId int64, params model.UpdateFeedParams) (bool, error) {
	_, err := s.db.ExecContext(context.Background(), `
		update feeds set
			title     = coalesce($2, title),
			feed_link = coalesce($3, feed_link),
			folder_id = case when $4 then $5 else folder_id end,
			icon      = case when $6 then $7 else icon end
		where id = $1
	`,
		feedId,
		params.Title,
		params.FeedLink,
		params.FolderID.Set,
		params.FolderID.Value,
		params.Icon.Set,
		params.Icon.Value,
	)
	if err != nil {
		log.Print(err)
		return false, fmt.Errorf("update feed: %w", err)
	}
	return true, nil
}

func (s *PostgresStorage) ListFeeds() []model.Feed {
	result := make([]model.Feed, 0)
	rows, err := s.db.QueryContext(context.Background(), `
		select id, folder_id, title, description, link, feed_link, icon
		from feeds
		order by lower(title)
	`)
	if err != nil {
		log.Print(err)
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
			log.Print(err)
			return result
		}
		result = append(result, f)
	}
	if err := rows.Err(); err != nil {
		log.Print(err)
	}
	return result
}

func (s *PostgresStorage) GetFeed(id int64) *model.Feed {
	var f model.Feed
	err := s.db.QueryRowContext(context.Background(), `
		select
			id, folder_id, title, link, feed_link,
			icon
		from feeds where id = $1
	`, id).Scan(
		&f.Id, &f.FolderId, &f.Title, &f.Link, &f.FeedLink,
		&f.Icon,
	)
	if err != nil {
		if err != sql.ErrNoRows {
			log.Print(err)
		}
		return nil
	}
	return &f
}
