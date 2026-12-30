# upcoming

- (breaking): removed PostgreSQL
- (breaking): removed the login (`-auth`, `-auth-file`, `YARR_AUTH`, `YARR_AUTHFILE`)
  require it at a reverse proxy
- (breaking): removed built-in TLS
- (breaking): removed `-log-file`
- (breaking): the desktop apps, release binaries and `-open` flag are removed, run the Docker image instead
- (breaking): the Fever API (/fever) is removed
- (breaking): requests from other websites are rejected (CSRF)
- (breaking): requests for an unknown host name are rejected (DNS rebinding)
- (breaking): removed "Read Here", its "i" shortcut and the /api/items/{id}/crawl endpoint
- (breaking): removed `-client-timeout`
- (breaking): the Docker image runs as user 1000
- (feat) Docker image for ARMv7 (`linux/arm/v7`)
- (fix) -help no longer prints environment variable values
- (fix) stopping yarr lets open requests finish, for up to 8 seconds
- (fix) articles without an ID and date added again on every refresh
- (fix) articles lost when a feed failed to parse or be stored, but was marked as already fetched
- (fix) SQLite database locks leaving items unsaved on refresh (thanks to @vovavili)
- (fix) adding a known feed again without a folder, or importing it, no longer removes it from its folder
- (fix) changing a feed's link kept the old address's cache markers and error, and a blank link is now rejected
- (fix) articles lost when a feed contained several of the same IDs
- (fix) "Mark All Read" also marked articles that arrived after the list was loaded
- (fix) load JSON feeds with a number as article ID or a fractional attachment duration
- (fix) ignore a negative or huge auto-refresh rate
- (fix) fetch feeds imported during a refresh
- (fix) report an error instead of crashing when a feed or folder cannot be saved
- (fix) `-base /` broke the whole UI
- (fix) resolve relative article links
- (fix) attached media no longer sends the address of yarr to external sites
- (fix) adding a site that redirects no longer breaks its relative feed links
- (fix) show players for videos in RSS feeds and attachments in Atom feeds
- (fix) SVG styling in articles can no longer load files from external sites
- (fix) imported OPML feeds that only have a `title` are no longer named after their URL
- (fix) invalid JSON feed is no longer accepted as an empty feed
- (fix) do not show entity codes (e.g. `&amp;`) in media captions and names
- (fix) skip empty entries on OPML import
- (fix) keep the article text size readable
- (fix) report failed deletes, stars and mark read instead of showing them as done
- (fix) a search of only spaces no longer shows an empty list
- (fix) do not offer the WordPress API as a feed
- (fix) retry loading more articles after an error
- (fix) a network error no longer leaves "Refreshing" on screen
- (fix) forget a deleted feed or folder, so a reload does not show an empty list
- (fix) `r` and `R` work with non-Latin keyboard layouts
- (fix) report an error when the list of failed feeds cannot be read
- (fix) pressing `s` or `r` twice quickly no longer counts the article twice
- (fix) show embedded videos whose link starts with `//`
- (fix) block embedded frames whose link has no host name
- (fix) choose between several found feeds with the keyboard
- (fix) screen readers name the layout buttons in your language
- (fix) the browser keeps the app's files and downloads them again only after they change

# v3.0 (2026-12-24)

- (new) UI cleanup and reorganisations
- (new) two-column layout with expandable article rows
- (new) fullscreen toggle for article view
- (new) `-client-timeout` flag and `YARR_CLIENT_TIMEOUT` environment variable (thanks to @houfukude for suggestion)
- (fix) JSON feed support: support media attachments, discover `application/feed+json` links
- (fix) parsing relative URLs in feeds
- (fix) parsing Atom feeds with dates as GUID or omitted `isPermalink`
- (fix) parsing media content inside `media:group`
- (fix) parsing feeds with `xml-stylesheet` processing instructions (thanks to @vadz for the report)
- (fix) parsing feed dates in edge cases
- (fix) XSS injection in content sanitizer (thanks to Matthew Hogg for discovery)
- (fix) preserving SVG filter attributes in content sanitizer
- (fix) stretched images in article content (thanks to @z76k for the report)
- (fix) duplicate image attachments showing in article content (thanks to @z76k for the report)
- (fix) "Read Here" preserving body content and sibling order
- (fix) article fallback fonts for CJK serif/monospace (thanks to @gengyue2468)
- (fix) Fever API authentication with `multipart/form-data` clients such as Newsflash (thanks to @dbodyas)
- (fix) Fever API item marking errors
- (fix) crash when API updates a feed with null values
- (fix) filename extension for Windows CLI builds (thanks to @lux-liang and @junakavora)
- (fix) limit response body size for feeds, page crawls, favicons and Fever API
- (fix) feed discovery from recursing indefinitely
- (fix) block crawler access to unspecified/wildcard IP addresses
- (fix) redact the PostgreSQL password from the startup log (thanks to @martint17r)
- (fix) make auth cookie inaccessible from JavaScript
- (etc) database-specific full-text search improvements
- (etc) frontend rewritten from Vue to Preact, cutting bundle size by half
- (etc) faster feed/folder stats via database index
- (etc) sliding auth session expiration while active
- (etc) docker image sets defaults via `YARR_ADDR`/`YARR_DB` instead of `CMD`, so options can be passed without repeating them (thanks to @martint17r)

# v2.9 (2026-09-07)

- (new) show API errors notifications
- (fix) delayed initial render of feeds (thanks to @Digitalone1 for the report)
- (fix) changing font size for articles (thanks to @iredmail for the report)
- (fix) handling malformed authfiles
- (fix) article dates translations
- (etc) cosmetic UI changes and fixes
- (etc) frontend refactoring (vue 2 -> 3, bootstrap 4 -> 5)

# v2.8 (2026-07-16)

- (new) add system-based light/dark theme
- (new) support for HTTP/2 (thanks to @Dean-Corso for the report)
- (fix) displaying correct title for custom Youtube feeds
- (fix) mark items as read performance degradation (thanks to @DigitalOne1 for the report)
- (etc) do not auto-refresh feeds on startup
- (etc) show current feed/folder in search placeholder

# v2.7 (2026-06-24)

- (new) initial PostgreSQL support
- (new) i18n: English, Chinese, French, German, Japanese, Portuguese, Russian, Spanish
- (fix) articles not resetting immediately after feed/filter selection (thank to @scratchmex for the report)
- (fix) crash on empty article list with article is selected (thanks to @rksvc)
- (fix) invalid article title in RSS feeds with media containing titles (thanks to @bwwu-git for the report)
- (fix) missing image enclosures in certain RSS feeds (thanks to @palinek for the report)
- (fix) parsing namespaced legacy RSS feeds (thanks to @f100024)
- (fix) marking feeds read in Fever API (thanks to @weskoop)
- (etc) systray improvements for macOS

# v2.6 (2025-11-24)

- (new) serve on unix socket (thanks to @rvighne)
- (new) more auto-refresh options: 12h & 24h (thanks to @aswerkljh for suggestion)
- (fix) smooth scrolling on iOS (thanks to gatheraled)
- (fix) displaying youtube shorts in "Read Here" (thanks to @Dean-Corso for the report)
- (etc) theme-color support (thanks to @asimpson)
- (etc) cookie security measures (thanks to Tom Fitzhenry)
- (etc) restrict access to internal IPs for page crawler (thanks to Omar Kurt)

# v2.5 (2025-03-26)

- (new) Fever API support (thanks to @icefed)
- (new) editable feed link (thanks to @adaszko)
- (new) switch to feed by clicking the title in the article page (thanks to @tarasglek for suggestion)
- (new) support multiple media links
- (new) next/prev article navigation buttons (thanks to @tillcash)
- (fix) duplicate articles caused by the same feed addition (thanks to @adaszko)
- (fix) relative article links (thanks to @adazsko for the report)
- (fix) atom article links stored in id element (thanks to @adazsko for the report)
- (fix) parsing atom feed titles (thanks to @wnh)
- (fix) sorting same-day batch articles (thanks to @lamescholar for the report)
- (fix) showing login page in the selected theme (thanks to @feddiriko for the report)
- (fix) parsing atom feeds with html elements (thanks to @tillcash & @toBeOfUse for the report, @krkk for the fix)
- (fix) parsing feeds with missing guids (thanks to @hoyii for the report)
- (fix) sending actual client version to servers (thanks to @aidanholm)
- (fix) error caused by missing config dir (thanks to @timster)
- (etc) load external images with no-referrer policy (thanks to @tillcash for the report)
- (etc) open external links with no-referrer policy (thanks to @donovanglover)
- (etc) show article content in the list if title is missing (thanks to @asimpson for suggestion)
- (etc) accessibility improvements (thanks to @tseykovets)

# v2.4 (2023-08-15)

- (new) ARM build support (thanks to @tillcash & @fenuks)
- (new) auth configuration via param or env variable (thanks to @pierreprinetti)
- (new) web app manifest for an app-like experience on mobile (thanks to @qbit)
- (fix) concurrency issue crashing the app (thanks to @quoing)
- (fix) favicon visibility in dark mode (thanks to @caycaycarly for the report)
- (fix) autoloading more articles not working in certain edge cases (thanks to @fenuks for the report)
- (fix) handle Google URL redirects in "Read Here" (thanks to @cubbei for discovery)
- (fix) handle failures to extract content in "Read Here" (thanks to @grigio for the report)
- (fix) article view width for high resolution screens (thanks to @whaler-ragweed for the report)
- (fix) make newly added feed searchable (thanks to @BMorearty for the report)
- (fix) feed/article selection accessibility via arrow keys (thanks to @grigio and @tillcash)
- (fix) keyboard shortcuts in Firefox (thanks to @kaloyan13)
- (fix) keyboard shortcuts in non-English layouts (thanks to @kaloyan13)
- (fix) sorting articles with timezone information (thanks to @x2cf)
- (fix) handling links set in guid only for certain feeds (thanks to @adaszko for the report)
- (fix) crashes caused by feed icon endpoint (thanks to @adaszko)

# v2.3 (2022-05-03)

- (fix) handling encodings (thanks to @f100024 & @fserb)
- (fix) parsing xml feeds with illegal characters (thanks to @stepelu for the report)
- (fix) old articles reappearing as unread (thanks to @adaszko for the report)
- (fix) item list scrolling issue on large screens (thanks to @bielej for the report)
- (fix) keyboard shortcuts color in dark mode (thanks to @John09f9 for the report)
- (etc) autofocus when adding a new feed (thanks to @lakuapik)

# v2.2 (2021-11-20)

- (fix) windows console support (thanks to @dufferzafar for the report)
- (fix) remove html tags from article titles (thanks to Alex Went for the report)
- (etc) autoselect current folder when adding a new feed (thanks to @krkk)
- (etc) folder/feed settings menu available across all filters

# v2.1 (2021-08-16)

- (new) configuration via env variables
- (fix) missing `content-type` headers (thanks to @verahawk for the report)
- (fix) handle opml files not following the spec (thanks to @huangnauh for the report)
- (fix) pagination in unread/starred feeds (thanks to @Farow for the report)
- (fix) handling feeds with non-utf8 encodings (thanks to @fserb for the report)
- (fix) errors caused by empty feeds (thanks to @decke)
- (fix) recognize all audio mime types as podcasts (thanks to @krkk)
- (fix) ui tweaks (thanks to @Farow)

# v2.0 (2021-04-18)

- (new) user interface tweaks
- (new) feed parser fully rewritten
- (new) show youtube/vimeo iframes in "read here"
- (new) keyboard shortcuts for article scrolling & toggling "read here"
- (new) more options for auto-refresh intervals
- (fix) `-base` not serving static files (thanks to @vfaronov)
- (etc) 3rd-party dependencies reduced to the bare minimum

special thanks to @tillcash for feedback & suggestions.

# v1.4 (2021-03-11)

- (new) keyboard shortcuts (thanks to @Duarte-Dias)
- (new) show podcast audio
- (fix) deleting feeds
- (etc) minor ui tweaks & changes

# v1.3 (2021-02-18)

- (fix) log out functionality if authentication is set
- (fix) import opml if authentication is set
- (fix) login page if authentication is set (thanks to @einschmidt)

# v1.2 (2021-02-11)

- (new) autorefresh rate
- (new) reduced bandwidth usage via stateful http headers `last-modified/etag`
- (new) show feed errors in feed management modal
- (new) `-open` flag for automatically opening the server url
- (new) `-base` flag for serving urls under non-root path (thanks to @hcl)
- (new) `-auth-file` flag for authentication
- (new) `-cert-file` & `-key-file` flags for TLS
- (fix) wrapping long words in the ui to prevent vertical scroll
- (fix) increased toolbar height in mobile/tablet layout (thanks to @einschmidt)

# v1.1 (2020-10-05)

- (new) responsive design
- (fix) server crash on favicon fetch timeout (reported by @minioin)
- (fix) handling byte order marks in feeds (reported by @ilaer)
- (fix) deleting a feed raises exception in the ui if the feed's items are shown.

# v1.0 (2020-09-24)

Initial Release
