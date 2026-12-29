package worker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/davidkuridza/yarr/src/client"
	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

type feedIDContextKey struct{}

func contextSetFeedID(ctx context.Context, feedID int64) context.Context {
	return context.WithValue(ctx, feedIDContextKey{}, feedID)
}

func contextGetFeedID(ctx context.Context) (int64, error) {
	feedID, ok := ctx.Value(feedIDContextKey{}).(int64)
	if !ok {
		return 0, errors.New("feed id missing from context")
	}
	return feedID, nil
}

type feedStateStore struct {
	db storage.Storage
}

func NewFeedStateStore(db storage.Storage) client.StateStore {
	return &feedStateStore{db: db}
}

func (s *feedStateStore) Get(ctx context.Context) (client.State, error) {
	feedID, err := contextGetFeedID(ctx)
	if err != nil {
		return client.State{}, err
	}
	state, err := s.db.GetFeedState(feedID)
	if errors.Is(err, model.ErrFeedStateNotFound) {
		return client.State{}, nil
	}
	if err != nil {
		return client.State{}, fmt.Errorf("get: %w", err)
	}
	return client.State{
		ETag:         state.HTTPEtag,
		LastModified: state.HTTPLastModified,
	}, nil
}

func saveFeedState(db storage.Storage, feedID int64, state client.State) error {
	now := time.Now().UTC()
	_, err := db.UpdateFeedState(feedID, model.UpdateFeedStateParams{
		HTTPLastModified: &state.LastModified,
		HTTPEtag:         &state.ETag,
		LastRefreshed:    &now,
	})
	if err != nil {
		return fmt.Errorf("save feed state: %w", err)
	}
	return nil
}
