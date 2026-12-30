package worker

import (
	"context"
	"errors"
	"testing"

	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

func newTestDB(t *testing.T) storage.Storage {
	t.Helper()
	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestLoadFeedState(t *testing.T) {
	t.Parallel()

	db := newTestDB(t)
	feed := db.CreateFeed(model.CreateFeedParams{Title: "Test", FeedLink: "http://example.com"})
	lmod := "Wed, 04 Mar 2026 05:06:07 GMT"
	etag := "v1"
	if err := db.UpdateFeedState(feed.Id, model.UpdateFeedStateParams{HTTPLastModified: &lmod, HTTPEtag: &etag}); err != nil {
		t.Fatal(err)
	}

	state := loadFeedState(context.Background(), db, feed.Id)
	if want := (feedState{ETag: etag, LastModified: lmod}); state != want {
		t.Errorf("state = %+v; want %+v", state, want)
	}
}

func TestLoadFeedStateMissing(t *testing.T) {
	t.Parallel()

	db := newTestDB(t)
	feed := db.CreateFeed(model.CreateFeedParams{Title: "Test", FeedLink: "http://example.com"})

	state := loadFeedState(context.Background(), db, feed.Id)
	if state != (feedState{}) {
		t.Errorf("state = %+v; want empty", state)
	}
}

type unreadableStateStorage struct {
	storage.Storage
}

func (unreadableStateStorage) GetFeedState(int64) (*model.FeedState, error) {
	return &model.FeedState{HTTPEtag: "stale"}, errors.New("db down")
}

func TestLoadFeedStateReadError(t *testing.T) {
	t.Parallel()

	state := loadFeedState(context.Background(), unreadableStateStorage{}, 1)
	if state != (feedState{}) {
		t.Errorf("state = %+v; want empty", state)
	}
}

func TestSaveFeedState(t *testing.T) {
	t.Parallel()

	db := newTestDB(t)
	feed := db.CreateFeed(model.CreateFeedParams{Title: "Test", FeedLink: "http://example.com"})

	err := saveFeedState(db, feed.Id, feedState{
		ETag:         "v2",
		LastModified: "Thu, 07 May 2026 08:09:10 GMT",
	})
	if err != nil {
		t.Fatal(err)
	}

	state, err := db.GetFeedState(feed.Id)
	if err != nil {
		t.Fatal(err)
	}
	if state == nil {
		t.Fatal("expected state, got nil")
	}
	if state.HTTPEtag != "v2" {
		t.Errorf("HTTPEtag = %q; want %q", state.HTTPEtag, "v2")
	}
	if state.HTTPLastModified != "Thu, 07 May 2026 08:09:10 GMT" {
		t.Errorf("HTTPLastModified = %q", state.HTTPLastModified)
	}
}
