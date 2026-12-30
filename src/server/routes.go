package server

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/davidkuridza/yarr/src/content/htmlutil"
	"github.com/davidkuridza/yarr/src/content/sanitizer"
	"github.com/davidkuridza/yarr/src/parser/opml"
	"github.com/davidkuridza/yarr/src/server/middleware"
	"github.com/davidkuridza/yarr/src/storage/model"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("write json", "error", err)
	}
}

func writeHTML(w http.ResponseWriter, status int, tmpl *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(status)
	if err := tmpl.Execute(w, data); err != nil {
		slog.Error("write html", "error", err)
	}
}

func withETag(files fs.FS, next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if data, err := fs.ReadFile(files, r.PathValue("path")); err == nil {
			sum := sha256.Sum256(data)
			w.Header().Set("ETag", fmt.Sprintf(`W/"%x"`, sum[:8]))
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	}
}

func (s *Server) Handler() http.Handler {
	staticFS := http.FileServer(http.FS(s.StaticFS))

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", s.handleIndex)
	mux.HandleFunc("/static/{path...}", withETag(s.StaticFS, http.StripPrefix("/static/", staticFS)))
	mux.HandleFunc("/manifest.json", s.handleManifest)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/folders", s.handleFolderList)
	mux.HandleFunc("/api/folders/{id}", s.handleFolder)
	mux.HandleFunc("/api/feeds", s.handleFeedList)
	mux.HandleFunc("/api/feeds/refresh", s.handleFeedRefresh)
	mux.HandleFunc("/api/feeds/errors", s.handleFeedErrors)
	mux.HandleFunc("/api/feeds/{id}", s.handleFeed)
	mux.HandleFunc("/api/items", s.handleItemList)
	mux.HandleFunc("/api/items/{id}", s.handleItem)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/opml/import", s.handleOPMLImport)
	mux.HandleFunc("/opml/export", s.handleOPMLExport)

	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(denyCrossOrigin))

	handler := middleware.Base(csrf.Handler(mux), s.BasePath)

	hosts := s.Hosts
	if !strings.HasPrefix(s.Addr, "unix:") {
		hosts = append(slices.Clone(hosts), s.Addr)
	}

	return middleware.Gzip(middleware.Hosts(handler, hosts))
}

func denyCrossOrigin(w http.ResponseWriter, r *http.Request) {
	slog.WarnContext(
		r.Context(),
		"rejected cross-origin request",
		"method", r.Method,
		"path", r.URL.Path,
		"origin", r.Header.Get("Origin"),
		"host", r.Host,
	)
	w.WriteHeader(http.StatusForbidden)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	settings := s.Storage.GetSettings()

	writeHTML(w, http.StatusOK, s.Template.Lookup("index.html"), map[string]any{
		"settings": settings,
	})
}

func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"$schema":     "https://json.schemastore.org/web-manifest-combined.json",
		"name":        "yarr!",
		"short_name":  "yarr",
		"description": "yet another rss reader",
		"display":     "standalone",
		"start_url":   "/" + strings.TrimPrefix(s.BasePath, "/"),
		"icons": []map[string]any{
			{
				"src":   s.BasePath + "/static/favicon.png",
				"sizes": "64x64",
				"type":  "image/png",
			},
		},
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	var running int32
	if s.Scheduler != nil {
		running = s.Scheduler.FeedsPending()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"running": running,
		"stats":   s.Storage.FeedStats(),
	})
}

func (s *Server) handleFolderList(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.Storage.ListFolders())
	case http.MethodPost:
		var body FolderCreateForm
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			slog.WarnContext(r.Context(), "create folder: decode body", "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if len(body.Title) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Folder title missing."})
			return
		}
		folder := s.Storage.CreateFolder(body.Title)
		if folder == nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, folder)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleFolder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut:
		var body FolderUpdateForm
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			slog.WarnContext(r.Context(), "update folder: decode body", "folder_id", id, "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := s.Storage.UpdateFolder(id, model.UpdateFolderParams{
			Title:      body.Title,
			IsExpanded: body.IsExpanded,
		}); err != nil {
			slog.ErrorContext(r.Context(), "update folder", "folder_id", id, "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		if !s.Storage.DeleteFolder(id) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleFeedRefresh(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		if s.Scheduler != nil {
			s.Scheduler.RefreshFeeds(r.Context())
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleFeedErrors(w http.ResponseWriter, r *http.Request) {
	states, err := s.Storage.ListFeedStates()
	if err != nil {
		slog.ErrorContext(r.Context(), "list feed errors", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	feedErrors := make(map[int64]string)
	for _, state := range states {
		if state.LastError != "" {
			feedErrors[state.FeedID] = state.LastError
		}
	}
	writeJSON(w, http.StatusOK, feedErrors)
}

func (s *Server) handleFeedList(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.Storage.ListFeeds())
	case http.MethodPost:
		var form FeedCreateForm
		if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
			slog.WarnContext(r.Context(), "create feed: decode body", "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		feedLink := FeedLink{URL: form.Url, Title: form.Title}
		result, err := s.Ingestor.AddFeed(r.Context(), s.Storage, feedLink)
		switch {
		case errors.Is(err, ErrNotStored):
			slog.ErrorContext(r.Context(), "create feed", "url", feedLink.URL, "error", err)
			w.WriteHeader(http.StatusInternalServerError)
		case err != nil:
			slog.WarnContext(r.Context(), "create feed: discover", "url", feedLink.URL, "error", err)
			writeJSON(w, http.StatusOK, map[string]any{"status": "notfound"})
		case len(result.Choices) > 0:
			writeJSON(
				w,
				http.StatusOK,
				map[string]any{"status": "multiple", "choice": result.Choices},
			)
		case result.Feed != nil:
			feed := result.Feed
			if form.FolderID != nil {
				if err := s.Storage.UpdateFeed(
					feed.Id,
					model.UpdateFeedParams{FolderID: model.SetNullable(form.FolderID)},
				); err != nil {
					slog.ErrorContext(r.Context(), "create feed: set folder", "feed_id", feed.Id, "error", err)
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				feed.FolderId = form.FolderID
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status": "success",
				"feed":   feed,
			})
		default:
			writeJSON(w, http.StatusOK, map[string]any{"status": "notfound"})
		}

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut:
		feed := s.Storage.GetFeed(id)
		if feed == nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		body := make(map[string]any)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			slog.WarnContext(r.Context(), "update feed: decode body", "feed_id", id, "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		params := model.UpdateFeedParams{}
		if title, ok := body["title"].(string); ok {
			params.Title = &title
		}
		if f_id, ok := body["folder_id"]; ok {
			if f_id == nil {
				params.FolderID = model.SetNullable[int64](nil)
			} else if num, ok := f_id.(float64); ok {
				folderId := int64(num)
				params.FolderID = model.SetNullable(&folderId)
			}
		}
		if link, ok := body["feed_link"].(string); ok {
			link = strings.TrimSpace(link)
			if link == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Feed link missing."})
				return
			}
			params.FeedLink = &link
		}
		if err := s.Storage.UpdateFeed(id, params); err != nil {
			slog.ErrorContext(r.Context(), "update feed", "feed_id", id, "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		if !s.Storage.DeleteFeed(id) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		item := s.Storage.GetItem(id)
		if item == nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// runtime fix for relative links
		if !htmlutil.IsAPossibleLink(item.Link) {
			if feed := s.Storage.GetFeed(item.FeedId); feed != nil {
				item.Link = htmlutil.AbsoluteUrl(item.Link, feed.Link)
			}
		}

		item.Content = sanitizer.Sanitize(item.Link, item.Content)
		for i, link := range item.MediaLinks {
			item.MediaLinks[i].Description = html.UnescapeString(link.Description)
		}

		writeJSON(w, http.StatusOK, item)
	case http.MethodPut:
		var body ItemUpdateForm
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			slog.WarnContext(r.Context(), "update item: decode body", "item_id", id, "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Status != nil {
			if !s.Storage.UpdateItem(id, model.UpdateItemParams{Status: body.Status}) {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleItemList(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		perPage := 20
		query := r.URL.Query()

		filter := model.ItemFilter{}
		if folderID, err := strconv.ParseInt(query.Get("folder_id"), 10, 64); err == nil {
			filter.FolderID = &folderID
		}
		if feedID, err := strconv.ParseInt(query.Get("feed_id"), 10, 64); err == nil {
			filter.FeedID = &feedID
		}
		if after, err := strconv.ParseInt(query.Get("after"), 10, 64); err == nil {
			filter.After = &after
		}
		if status := query.Get("status"); len(status) != 0 {
			statusValue := model.StatusValues[status]
			filter.Status = &statusValue
		}
		if search := query.Get("search"); len(search) != 0 {
			filter.Search = &search
		}
		newestFirst := query.Get("oldest_first") != "true"

		maxID := s.Storage.MaxItemID()
		items := s.Storage.ListItems(filter, perPage+1, newestFirst)
		hasMore := false
		if len(items) == perPage+1 {
			hasMore = true
			items = items[:perPage]
		}

		for i, item := range items {
			if item.Title == "" {
				text := htmlutil.ExtractText(item.Content)
				items[i].Title = htmlutil.TruncateText(text, 140)
			}
			items[i].Content = ""
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"list":     items,
			"has_more": hasMore,
			"max_id":   maxID,
		})
	case http.MethodPut:
		filter := model.MarkFilter{}

		query := r.URL.Query()
		if query.Has("folder_id") {
			folderID, err := strconv.ParseInt(query.Get("folder_id"), 10, 64)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			filter.FolderID = &folderID
		}
		if query.Has("feed_id") {
			feedID, err := strconv.ParseInt(query.Get("feed_id"), 10, 64)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			filter.FeedID = &feedID
		}
		if query.Has("max_id") {
			maxID, err := strconv.ParseInt(query.Get("max_id"), 10, 64)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			filter.MaxID = &maxID
		}
		if !s.Storage.MarkItemsRead(filter) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.Storage.GetSettings())
	case http.MethodPut:
		var params model.UpdateSettingsParams
		if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if s.Storage.UpdateSettings(params) {
			if s.Scheduler != nil && params.RefreshRate != nil {
				s.Scheduler.SetRefreshRate(*params.RefreshRate)
			}
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusBadRequest)
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleOPMLImport(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		file, _, err := r.FormFile("opml")
		if err != nil {
			slog.WarnContext(r.Context(), "import opml: open file", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if err := s.Ingestor.AddOPML(r.Context(), s.Storage, file); err != nil {
			status, level := http.StatusBadRequest, slog.LevelWarn
			if errors.Is(err, ErrNotStored) {
				status, level = http.StatusInternalServerError, slog.LevelError
			}
			slog.Log(r.Context(), level, "import opml", "error", err)
			w.WriteHeader(status)
			return
		}

		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleOPMLExport(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		filename := fmt.Sprintf("subscriptions_%s.opml", time.Now().Format("2006-01-02_15-04-05"))
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

		doc := opml.Folder{}

		feedsByFolderID := make(map[int64][]*model.Feed)
		for _, feed := range s.Storage.ListFeeds() {
			if feed.FolderId == nil {
				doc.Feeds = append(doc.Feeds, opml.Feed{
					Title:   feed.Title,
					FeedUrl: feed.FeedLink,
					SiteUrl: feed.Link,
				})
			} else {
				id := *feed.FolderId
				feedsByFolderID[id] = append(feedsByFolderID[id], &feed)
			}
		}

		for _, folder := range s.Storage.ListFolders() {
			folderFeeds := feedsByFolderID[folder.Id]
			if len(folderFeeds) == 0 {
				continue
			}
			opmlfolder := opml.Folder{Title: folder.Title}
			for _, feed := range folderFeeds {
				opmlfolder.Feeds = append(opmlfolder.Feeds, opml.Feed{
					Title:   feed.Title,
					FeedUrl: feed.FeedLink,
					SiteUrl: feed.Link,
				})
			}
			doc.Folders = append(doc.Folders, opmlfolder)
		}

		if _, err := w.Write([]byte(doc.OPML())); err != nil {
			slog.ErrorContext(r.Context(), "export opml: write", "error", err)
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
