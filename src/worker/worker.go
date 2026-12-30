package worker

import (
	"context"
	"log/slog"
	"math"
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
	db       storage.Storage
	client   *http.Client
	pending  atomic.Int32
	refresh  *time.Ticker
	reflock  sync.Mutex
	stopper  chan bool
	again    bool
	ratelock sync.Mutex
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
		slog.WarnContext(ctx, "find favicon", "feed_url", feed.FeedLink, "site_url", feed.Link, "error", err)
	}
	if icon != nil {
		if _, err := w.db.UpdateFeed(feed.Id, model.UpdateFeedParams{Icon: model.SetNullable(icon)}); err != nil {
			slog.ErrorContext(ctx, "save favicon", "feed_id", feed.Id, "error", err)
		}
	}
}

func (w *Worker) SetRefreshRate(minute int64) {
	w.ratelock.Lock()
	defer w.ratelock.Unlock()

	if w.stopper != nil {
		w.refresh.Stop()
		w.refresh = nil
		w.stopper <- true
		w.stopper = nil
	}

	if minute <= 0 || minute > int64(math.MaxInt64/time.Minute) {
		if minute != 0 {
			slog.Warn("auto-refresh: invalid rate, turned off", "minutes", minute)
		}
		return
	}

	w.stopper = make(chan bool)
	w.refresh = time.NewTicker(time.Minute * time.Duration(minute))

	go func(fire <-chan time.Time, stop <-chan bool, m int64) {
		slog.Debug("auto-refresh: starting", "minutes", m)
		for {
			select {
			case <-fire:
				slog.Debug("auto-refresh: firing", "minutes", m)
				if w.FeedsPending() == 0 {
					w.RefreshFeeds(context.Background())
				}
			case <-stop:
				slog.Debug("auto-refresh: stopping", "minutes", m)
				return
			}
		}
	}(w.refresh.C, w.stopper, minute)
}

func (w *Worker) RefreshFeeds(ctx context.Context) {
	w.reflock.Lock()
	defer w.reflock.Unlock()

	if w.pending.Load() > 0 {
		slog.InfoContext(ctx, "refresh already in progress, queued another")
		w.again = true
		return
	}

	feeds := w.db.ListFeeds()
	if len(feeds) == 0 {
		slog.DebugContext(ctx, "nothing to refresh")
		return
	}

	slog.InfoContext(ctx, "refreshing feeds", "count", len(feeds))
	w.pending.Store(int32(len(feeds))) //nolint:gosec
	// The refresh outlives the caller (e.g. an HTTP request), so drop its cancellation.
	go w.refresher(context.WithoutCancel(ctx), feeds)
}

func (w *Worker) refresher(ctx context.Context, feeds []model.Feed) {
	for len(feeds) > 0 {
		w.refreshRound(ctx, feeds)
		feeds = w.nextRound()
	}
}

func (w *Worker) nextRound() []model.Feed {
	w.reflock.Lock()
	defer w.reflock.Unlock()

	var feeds []model.Feed
	if w.again {
		w.again = false
		feeds = w.db.ListFeeds()
	}
	w.pending.Store(int32(len(feeds))) //nolint:gosec
	return feeds
}

func (w *Worker) refreshRound(ctx context.Context, feeds []model.Feed) {
	// w.db.ResetFeedErrors()

	srcqueue := make(chan model.Feed, len(feeds))
	dstqueue := make(chan refreshResult)

	for range NUM_WORKERS {
		go w.worker(ctx, srcqueue, dstqueue)
	}

	for _, feed := range feeds {
		srcqueue <- feed
	}
	for i := range feeds {
		w.store(<-dstqueue)
		if i < len(feeds)-1 {
			w.pending.Add(-1)
		}
	}
	close(srcqueue)
	close(dstqueue)

	slog.InfoContext(ctx, "finished refreshing feeds", "count", len(feeds))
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
		slog.Error("save feed state", "feed_id", result.feedID, "error", err)
	}
}

func (w *Worker) setFeedError(feedID int64, msg *string) {
	if _, err := w.db.UpdateFeedState(feedID, model.UpdateFeedStateParams{LastError: msg}); err != nil {
		slog.Error("update feed state", "feed_id", feedID, "error", err)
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
