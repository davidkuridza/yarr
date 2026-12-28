package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/davidkuridza/yarr/src/storage/model"
)

func (s *PostgresStorage) ListFeedStates() ([]model.FeedState, error) {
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

func (s *PostgresStorage) GetFeedState(feedID int64) (*model.FeedState, error) {
	var state model.FeedState
	err := s.db.QueryRowContext(context.Background(), `
		select
			feed_id
			, last_refreshed
			, last_error
			, http_lmod
			, http_etag
		from feed_states where feed_id = $1
	`, feedID).Scan(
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

func (s *PostgresStorage) UpdateFeedState(feedID int64, params model.UpdateFeedStateParams) (bool, error) {
	_, err := s.db.ExecContext(context.Background(), `
		insert into feed_states (
			feed_id
			, last_refreshed
			, last_error
			, http_lmod
			, http_etag
		)
		values (
			$1
			, coalesce($2, '1970-01-01 00:00:00+00'::timestamptz)
			, coalesce($3, '')
			, coalesce($4, '')
			, coalesce($5, '')
		)
		on conflict (feed_id) do update set
			last_refreshed = coalesce($2, feed_states.last_refreshed),
			last_error     = coalesce($3, feed_states.last_error),
			http_lmod      = coalesce($4, feed_states.http_lmod),
			http_etag      = coalesce($5, feed_states.http_etag)
	`,
		feedID,
		params.LastRefreshed,
		params.LastError,
		params.HTTPLastModified,
		params.HTTPEtag,
	)
	if err != nil {
		return false, fmt.Errorf("update feed state: %w", err)
	}
	return true, nil
}
