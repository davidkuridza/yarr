package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/davidkuridza/yarr/src/storage/model"
)

func (s *SQLiteStorage) ListFeedStates() ([]model.FeedState, error) {
	rows, err := s.db.QueryContext(context.Background(), `
		select
			feed_id
			, last_refreshed
			, last_error
			, http_lmod
			, http_etag
		from feed_states
	`)
	if err != nil {
		return nil, fmt.Errorf("list feed states: query: %w", err)
	}
	defer func() { _ = rows.Close() }()

	states := make([]model.FeedState, 0)
	for rows.Next() {
		var state model.FeedState
		err := rows.Scan(
			&state.FeedID,
			&state.LastRefreshed,
			&state.LastError,
			&state.HTTPLastModified,
			&state.HTTPEtag,
		)
		if err != nil {
			return nil, fmt.Errorf("list feed states: scan: %w", err)
		}
		states = append(states, state)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list feed states: err: %w", err)
	}
	return states, nil
}

func (s *SQLiteStorage) GetFeedState(feedID int64) (*model.FeedState, error) {
	var state model.FeedState
	err := s.db.QueryRowContext(context.Background(), `
		select
			feed_id
			, last_refreshed
			, last_error
			, http_lmod
			, http_etag
		from feed_states where feed_id = :id
	`, sql.Named("id", feedID)).Scan(
		&state.FeedID,
		&state.LastRefreshed,
		&state.LastError,
		&state.HTTPLastModified,
		&state.HTTPEtag,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrFeedStateNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get feed state: %w", err)
	}
	return &state, nil
}

func (s *SQLiteStorage) UpdateFeedState(feedID int64, params model.UpdateFeedStateParams) (bool, error) {
	_, err := s.db.ExecContext(context.Background(), `
		insert into feed_states (
			feed_id
			, last_refreshed
			, last_error
			, http_lmod
			, http_etag
		)
		values (
			:id
			, coalesce(:last_refreshed, 0)
			, coalesce(:last_error, '')
			, coalesce(:http_lmod, '')
			, coalesce(:http_etag, '')
		)
		on conflict (feed_id) do update set
			last_refreshed = coalesce(:last_refreshed, last_refreshed),
			last_error     = coalesce(:last_error, last_error),
			http_lmod      = coalesce(:http_lmod, http_lmod),
			http_etag      = coalesce(:http_etag, http_etag)
	`,
		sql.Named("id", feedID),
		sql.Named("last_refreshed", params.LastRefreshed),
		sql.Named("last_error", params.LastError),
		sql.Named("http_lmod", params.HTTPLastModified),
		sql.Named("http_etag", params.HTTPEtag),
	)
	if err != nil {
		return false, fmt.Errorf("update feed state: %w", err)
	}
	return true, nil
}
