package worker

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/davidkuridza/yarr/src/parser/opml"
	"github.com/davidkuridza/yarr/src/server"
	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

var (
	_ server.FeedScheduler = (*Worker)(nil)
	_ server.FeedIngestor  = (*Worker)(nil)
)

func (w *Worker) AddFeed(ctx context.Context, store storage.Storage, link server.FeedLink) (server.AddFeedResult, error) {
	result, err := DiscoverFeed(ctx, w.client, link.URL)
	if err != nil {
		return server.AddFeedResult{}, err
	}

	if len(result.Sources) > 0 {
		choices := make([]server.FeedLink, len(result.Sources))
		for i, source := range result.Sources {
			choices[i] = server.FeedLink{
				URL:   source.URL,
				Title: source.Title,
			}
		}
		return server.AddFeedResult{Choices: choices}, nil
	}

	if result.Feed == nil {
		return server.AddFeedResult{}, errors.New("no feed found")
	}

	title := result.Feed.Title
	if link.Title != "" {
		title = link.Title
	}

	feed := store.CreateFeed(model.CreateFeedParams{
		Title:    title,
		Link:     result.Feed.SiteURL,
		FeedLink: result.FeedLink,
	})
	if feed == nil {
		return server.AddFeedResult{}, fmt.Errorf("add feed: %w", server.ErrNotStored)
	}
	items := ConvertItems(result.Feed.Items, *feed)
	if len(items) > 0 && !store.CreateItems(items) {
		msg := "failed to save items"
		w.setFeedError(feed.Id, &msg)
	}
	if feed.Icon == nil {
		// A cancelled lookup would save an empty icon for good.
		w.FindFeedFavicon(context.WithoutCancel(ctx), *feed)
	}
	return server.AddFeedResult{Feed: feed}, nil
}

func (w *Worker) AddOPML(ctx context.Context, store storage.Storage, file io.Reader) error {
	doc, err := opml.Parse(file)
	if err != nil {
		return fmt.Errorf("add opml: %w", err)
	}

	var failed bool
	create := func(f opml.Feed, folderID *int64) {
		feed := store.CreateFeed(model.CreateFeedParams{
			Title:    f.Title,
			Link:     f.SiteUrl,
			FeedLink: f.FeedUrl,
			FolderID: folderID,
		})
		failed = failed || feed == nil
	}
	for _, f := range doc.Feeds {
		create(f, nil)
	}
	for _, f := range doc.Folders {
		var folderID *int64
		if folder := store.CreateFolder(f.Title); folder != nil {
			folderID = &folder.Id
		} else {
			failed = true
		}
		for _, ff := range f.AllFeeds() {
			create(ff, folderID)
		}
	}

	w.RefreshFeeds(ctx)
	if failed {
		return fmt.Errorf("add opml: %w", server.ErrNotStored)
	}
	return nil
}
