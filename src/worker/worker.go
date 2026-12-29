package worker

import (
	"context"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/davidkuridza/yarr/src/client"
	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

const NUM_WORKERS = 4

type refreshResult struct {
	feedID int64
	items  []model.Item
	state  client.State
}

type Worker struct {
	db      storage.Storage
	client  *http.Client
	pending atomic.Int32
	refresh *time.Ticker
	reflock sync.Mutex
	stopper chan bool
}

func NewWorker(db storage.Storage, client *http.Client) *Worker {
	return &Worker{db: db, client: client}
}

func (w *Worker) FeedsPending() int32 {
	return w.pending.Load()
}

func (w *Worker) StartFeedCleaner() {
	go w.db.DeleteOldItems()
	ticker := time.NewTicker(time.Hour * 24)
	go func() {
		for {
			<-ticker.C
			w.db.DeleteOldItems()
		}
	}()
}

func (w *Worker) FindFeedFavicon(ctx context.Context, feed model.Feed) {
	icon, err := findFavicon(ctx, w.client, feed.Link, feed.FeedLink)
	if err != nil {
		log.Printf("Failed to find favicon for %s (%s): %s", feed.FeedLink, feed.Link, err)
	}
	if icon != nil {
		if _, err := w.db.UpdateFeed(feed.Id, model.UpdateFeedParams{Icon: model.SetNullable(icon)}); err != nil {
			log.Printf("Failed to save favicon for %s: %s", feed.FeedLink, err)
		}
	}
}

func (w *Worker) SetRefreshRate(minute int64) {
	if w.stopper != nil {
		w.refresh.Stop()
		w.refresh = nil
		w.stopper <- true
		w.stopper = nil
	}

	if minute == 0 {
		return
	}

	w.stopper = make(chan bool)
	w.refresh = time.NewTicker(time.Minute * time.Duration(minute))

	go func(fire <-chan time.Time, stop <-chan bool, m int64) {
		log.Printf("auto-refresh %dm: starting", m)
		for {
			select {
			case <-fire:
				log.Printf("auto-refresh %dm: firing", m)
				w.RefreshFeeds(context.Background())
			case <-stop:
				log.Printf("auto-refresh %dm: stopping", m)
				return
			}
		}
	}(w.refresh.C, w.stopper, minute)
}

func (w *Worker) RefreshFeeds(ctx context.Context) {
	w.reflock.Lock()
	defer w.reflock.Unlock()

	if w.pending.Load() > 0 {
		log.Print("Refreshing already in progress")
		return
	}

	feeds := w.db.ListFeeds()
	if len(feeds) == 0 {
		log.Print("Nothing to refresh")
		return
	}

	log.Print("Refreshing feeds")
	w.pending.Store(int32(len(feeds))) //nolint:gosec
	// The refresh outlives the caller (e.g. an HTTP request), so drop its cancellation.
	go w.refresher(context.WithoutCancel(ctx), feeds)
}

func (w *Worker) refresher(ctx context.Context, feeds []model.Feed) {
	// w.db.ResetFeedErrors()

	srcqueue := make(chan model.Feed, len(feeds))
	dstqueue := make(chan refreshResult)

	for range NUM_WORKERS {
		go w.worker(ctx, srcqueue, dstqueue)
	}

	for _, feed := range feeds {
		srcqueue <- feed
	}
	for range feeds {
		w.store(<-dstqueue)
		w.pending.Add(-1)
	}
	close(srcqueue)
	close(dstqueue)

	log.Printf("Finished refreshing %d feeds", len(feeds))
}

func (w *Worker) store(result refreshResult) {
	if len(result.items) > 0 && !w.db.CreateItems(result.items) {
		msg := "failed to save items"
		w.setFeedError(result.feedID, &msg)
		return
	}
	if result.state == (client.State{}) {
		return
	}
	if err := saveFeedState(w.db, result.feedID, result.state); err != nil {
		log.Printf("Failed to update state of feed %d: %s", result.feedID, err)
	}
}

func (w *Worker) setFeedError(feedID int64, msg *string) {
	if _, err := w.db.UpdateFeedState(feedID, model.UpdateFeedStateParams{LastError: msg}); err != nil {
		log.Printf("Failed to update state of feed %d: %s", feedID, err)
	}
}

func (w *Worker) worker(ctx context.Context, srcqueue <-chan model.Feed, dstqueue chan<- refreshResult) {
	for feed := range srcqueue {
		empty := ""
		w.setFeedError(feed.Id, &empty)

		items, state, err := listItems(ctx, w.client, feed)
		if err != nil {
			errMsg := err.Error()
			w.setFeedError(feed.Id, &errMsg)
		}
		if len(items) > 0 && feed.Icon == nil {
			w.FindFeedFavicon(ctx, feed)
		}
		dstqueue <- refreshResult{
			feedID: feed.Id,
			items:  items,
			state:  state,
		}
	}
}
