package sqlite

import (
	"cmp"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/davidkuridza/yarr/src/storage/model"
)

type MediaLinks model.MediaLinks

func (m *MediaLinks) Scan(src any) error {
	var raw []byte
	switch data := src.(type) {
	case []byte:
		raw = data
	case string:
		raw = []byte(data)
	default:
		return nil
	}
	if err := json.Unmarshal(raw, m); err != nil {
		return fmt.Errorf("scan media links: %w", err)
	}
	return nil
}

func (m MediaLinks) Value() (driver.Value, error) {
	out, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal media links: %w", err)
	}
	return out, nil
}

func (s *SQLiteStorage) CreateItems(items []model.Item) bool {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		slog.Error("create items: begin", "error", err)
		return false
	}

	now := time.Now().UTC()

	slices.SortStableFunc(items, func(a, b model.Item) int {
		sa := a.Date.Format(time.RFC3339) + "::" + a.GUID
		sb := b.Date.Format(time.RFC3339) + "::" + b.GUID
		return cmp.Compare(sa, sb)
	})

	for _, item := range items {
		_, err = tx.ExecContext(context.Background(), `
			insert into items (
				guid, feed_id, title, link, date,
				content, media_links,
				date_arrived, last_arrived, status
			)
			values (
				:guid, :feed_id, :title, :link, strftime('%Y-%m-%d %H:%M:%f', :date),
				:content, :media_links,
				:date_arrived, :last_arrived, :status
			)
			on conflict (feed_id, guid) do update set
				last_arrived = :last_arrived`,
			sql.Named("guid", item.GUID),
			sql.Named("feed_id", item.FeedId),
			sql.Named("title", item.Title),
			sql.Named("link", item.Link),
			sql.Named("date", item.Date),
			sql.Named("content", item.Content),
			sql.Named("media_links", MediaLinks(item.MediaLinks)),
			sql.Named("date_arrived", now),
			sql.Named("last_arrived", now),
			sql.Named("status", item.Status),
		)
		if err != nil {
			slog.Error("create items: insert", "feed_id", item.FeedId, "error", err)
			if err = tx.Rollback(); err != nil {
				slog.Error("create items: rollback", "error", err)
				return false
			}
			return false
		}
	}
	if err = tx.Commit(); err != nil {
		slog.Error("create items: commit", "error", err)
		return false
	}
	return true
}

func listQueryPredicate(filter model.ItemFilter, newestFirst bool) (string, []any) {
	cond := make([]string, 0)
	args := make([]any, 0)
	if filter.FolderID != nil {
		cond = append(cond, "i.feed_id in (select id from feeds where folder_id = :folder_id)")
		args = append(args, sql.Named("folder_id", *filter.FolderID))
	}
	if filter.FeedID != nil {
		cond = append(cond, "i.feed_id = :feed_id")
		args = append(args, sql.Named("feed_id", *filter.FeedID))
	}
	if filter.Status != nil {
		cond = append(cond, "i.status = :status")
		args = append(args, sql.Named("status", *filter.Status))
	}
	if filter.Search != nil {
		words := strings.Fields(*filter.Search)
		terms := make([]string, len(words))
		for idx, word := range words {
			word = strings.ReplaceAll(word, "\"", "\"\"")
			terms[idx] = "\"" + word + "\"" + "*"
		}

		cond = append(
			cond,
			"i.id in (select rowid as id from search where search match :search)",
		)
		args = append(args, sql.Named("search", strings.Join(terms, " ")))
	}
	if filter.After != nil {
		compare := ">"
		if newestFirst {
			compare = "<"
		}
		cond = append(
			cond,
			fmt.Sprintf(
				"(i.date, i.id) %s (select date, id from items where id = :after_id)",
				compare,
			),
		)
		args = append(args, sql.Named("after_id", *filter.After))
	}
	predicate := "1"
	if len(cond) > 0 {
		predicate = strings.Join(cond, " and ")
	}

	return predicate, args
}

func (s *SQLiteStorage) ListItems(
	filter model.ItemFilter,
	limit int,
	newestFirst bool,
	withContent bool,
) []model.Item {
	predicate, args := listQueryPredicate(filter, newestFirst)
	result := make([]model.Item, 0)

	order := "date desc, id desc"
	if !newestFirst {
		order = "date asc, id asc"
	}

	selectCols := "i.id, i.guid, i.feed_id, i.title, i.link, i.date, i.status, i.media_links"
	if withContent {
		selectCols += ", i.content"
	} else {
		selectCols += ", '' as content"
	}
	//nolint:gosec
	query := fmt.Sprintf(`
		select %s
		from items i
		where %s
		order by %s
		limit %d
		`, selectCols, predicate, order, limit)
	rows, err := s.db.QueryContext(context.Background(), query, args...)
	if err != nil {
		slog.Error("list items: query", "error", err)
		return result
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var x model.Item
		err = rows.Scan(
			&x.Id, &x.GUID, &x.FeedId,
			&x.Title, &x.Link, &x.Date,
			&x.Status, (*MediaLinks)(&x.MediaLinks), &x.Content,
		)
		if err != nil {
			slog.Error("list items: scan", "error", err)
			return result
		}
		result = append(result, x)
	}
	if err := rows.Err(); err != nil {
		slog.Error("list items: rows", "error", err)
	}
	return result
}

func (s *SQLiteStorage) GetItem(id int64) *model.Item {
	i := &model.Item{}
	err := s.db.QueryRowContext(context.Background(), `
		select
			i.id, i.guid, i.feed_id, i.title, i.link, i.content,
			i.date, i.status, i.media_links
		from items i
		where i.id = :id
	`, sql.Named("id", id)).Scan(
		&i.Id, &i.GUID, &i.FeedId, &i.Title, &i.Link, &i.Content,
		&i.Date, &i.Status, (*MediaLinks)(&i.MediaLinks),
	)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			slog.Error("get item", "item_id", id, "error", err)
		}
		return nil
	}
	return i
}

func (s *SQLiteStorage) UpdateItem(id int64, params model.UpdateItemParams) bool {
	if params.Status == nil {
		return true
	}
	_, err := s.db.ExecContext(context.Background(), `update items set status = :status where id = :id`,
		sql.Named("status", *params.Status),
		sql.Named("id", id),
	)
	return err == nil
}

func (s *SQLiteStorage) MarkItemsRead(filter model.MarkFilter) bool {
	predicate, args := listQueryPredicate(model.ItemFilter{
		FolderID: filter.FolderID,
		FeedID:   filter.FeedID,
	}, false)
	if filter.MaxID != nil {
		predicate += " and i.id <= :max_id"
		args = append(args, sql.Named("max_id", *filter.MaxID))
	}
	//nolint:gosec
	query := fmt.Sprintf(`
		update items as i set status = %d
		where %s and i.status != %d
		`, model.READ, predicate, model.STARRED)
	_, err := s.db.ExecContext(context.Background(), query, args...)
	if err != nil {
		slog.Error("mark items read", "error", err)
	}
	return err == nil
}

func (s *SQLiteStorage) MaxItemID() int64 {
	var id int64
	err := s.db.QueryRowContext(context.Background(), `select coalesce(max(id), 0) from items`).Scan(&id)
	if err != nil {
		slog.Error("max item id", "error", err)
		return 0
	}
	return id
}

func (s *SQLiteStorage) FeedStats() []model.FeedStat {
	result := make([]model.FeedStat, 0)
	rows, err := s.db.QueryContext(context.Background(), fmt.Sprintf(`
		select
			feed_id,
			sum(case status when %d then 1 else 0 end),
			sum(case status when %d then 1 else 0 end)
		from items
		group by feed_id
	`, model.UNREAD, model.STARRED))
	if err != nil {
		slog.Error("feed stats: query", "error", err)
		return result
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		stat := model.FeedStat{}
		if err := rows.Scan(&stat.FeedId, &stat.UnreadCount, &stat.StarredCount); err != nil {
			slog.Error("feed stats: scan", "error", err)
			continue
		}
		result = append(result, stat)
	}
	if err := rows.Err(); err != nil {
		slog.Error("feed stats: rows", "error", err)
	}
	return result
}

var (
	itemsKeepSize = 50
	itemsKeepDays = 90
)

// DeleteOldItems deletes old articles from the database to clean up space.
//
// The rules:
//   - Never delete starred entries.
//   - Keep at least 50 latest items for each feed.
//   - Delete entries older than 90 days relative to the latest arrived item in the same feed.
func (s *SQLiteStorage) DeleteOldItems() {
	result, err := s.db.ExecContext(context.Background(), `
		delete from items
		where id in (
			select id
			from (
				select
					id,
					row_number() over (partition by feed_id order by date desc) as rn,
					last_arrived,
					max(last_arrived) over (partition by feed_id) as max_la
				from items
				where status != :starred_status
			)
			where rn > :keep_size
			  and last_arrived < datetime(max_la, :keep_days_limit)
		)`,
		sql.Named("starred_status", model.STARRED),
		sql.Named("keep_size", itemsKeepSize),
		sql.Named("keep_days_limit", fmt.Sprintf("-%d days", itemsKeepDays)),
	)
	if err != nil {
		slog.Error("delete old items: exec", "error", err)
		return
	}
	numDeleted, err := result.RowsAffected()
	if err == nil && numDeleted > 0 {
		slog.Info("deleted old items", "count", numDeleted)

		if _, err := s.db.ExecContext(context.Background(), "vacuum"); err != nil {
			slog.Error("delete old items: vacuum", "error", err)
		}
	}
}
