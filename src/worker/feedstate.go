package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

type feedState struct {
	ETag         string
	LastModified string
}

func loadFeedState(ctx context.Context, db storage.Storage, feedID int64) feedState {
	state, err := db.GetFeedState(feedID)
	if err != nil {
		if !errors.Is(err, model.ErrFeedStateNotFound) {
			slog.WarnContext(ctx, "load feed state", "feed_id", feedID, "error", err)
		}
		return feedState{}
	}
	return feedState{
		ETag:         state.HTTPEtag,
		LastModified: state.HTTPLastModified,
	}
}

func saveFeedState(db storage.Storage, feedID int64, state feedState) error {
	err := db.UpdateFeedState(feedID, model.UpdateFeedStateParams{
		HTTPLastModified: &state.LastModified,
		HTTPEtag:         &state.ETag,
	})
	if err != nil {
		return fmt.Errorf("save feed state: %w", err)
	}
	return nil
}
