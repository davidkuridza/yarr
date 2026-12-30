import { useEffect, useLayoutEffect, useRef } from "preact/hooks";
import { signal } from "@preact/signals";
import { useI18n } from "../i18n";
import type { AppSettings } from "../models/settings";
import type { AppRegistry } from "../models/registry";
import type { AppItemList } from "../models/itemlist";
import { classNames, dateTimeString, scrollPage } from "../utils";
import Dropdown from "./Dropdown";
import Icon from "./Icon";
import Tooltip from "./Tooltip";
import { events } from "../pubsub";

export const isFullscreen = signal(false);

interface ColumnItemProps {
  itemList: AppItemList;
  registry: AppRegistry;
  settings: AppSettings;
  show: "full" | "inline" | "none";
  scrollToActive?: () => void;
}

export default function ColumnItemView({
  itemList,
  registry,
  settings,
  show,
  scrollToActive,
}: ColumnItemProps) {
  const { t } = useI18n();

  const item = itemList.item.details.value;

  const contentRef = useRef<HTMLDivElement>(null);

  // reset on close; survives article-to-article navigation like before
  useEffect(() => {
    if (!item) isFullscreen.value = false;
  }, [item]);

  // start each article at the top
  useLayoutEffect(() => {
    if (contentRef.current) contentRef.current.scrollTop = 0;
  }, [item?.id]);

  useEffect(() => {
    if (show !== "full") return;
    return events.subscribe("scrollContent", direction => {
      if (contentRef.current) scrollPage(contentRef.current, direction);
    });
  }, [show]);

  if (show === "none") return null;

  if (!item)
    return (
      <div
        id="col-item"
        className={classNames("d-flex flex-column w-100", { "vh-100": show !== "inline" })}
        style={{ minWidth: 0 }}
      />
    );

  const feedId = item.feed_id;
  const feedTitle = registry.feedsById.value[feedId]?.title || "";

  const themeFont = settings.values.theme_font.value;
  const themeSize = settings.values.theme_size.value;
  const language = settings.values.language.value;

  const resizeText = (size: number) => {
    settings.update({ theme_size: Math.min(Math.max(0.5, +size.toFixed(1)), 3) });
  };

  const contentImages = (item.media_links || []).filter(
    l => l.type === "image" || l.type === "thumb",
  );
  const contentAudios = (item.media_links || []).filter(l => l.type === "audio");
  const contentVideos = (item.media_links || []).filter(l => l.type === "video");

  const navbar = (
    <div
      className={classNames("c-item-navbar", {
        "mt-5": show !== "inline",
        "is-inline": show === "inline",
      })}
      role="toolbar"
      aria-label={t("kb_next_prev_article")}>
      <button
        type="button"
        className="c-button-pill"
        aria-label={t("previous_article")}
        onClick={() => itemList.navigate(-1)}
        disabled={!itemList.canPrev.value}>
        <Icon name="chevron-left" />
      </button>
      <button
        type="button"
        className="c-button-pill"
        aria-label={t("next_article")}
        onClick={() => itemList.navigate(1)}
        disabled={!itemList.canNext.value}>
        <Icon name="chevron-right" />
      </button>
      <div className="border-start my-2" role="separator" />
      <button
        type="button"
        className="c-button-pill"
        aria-label={t("mark_starred")}
        onClick={() => itemList.item.toggle(item, "starred")}>
        <Icon name={item.status === "starred" ? "star-full" : "star"} />
      </button>
      <a
        className="c-button-pill"
        href={item.link}
        rel="noopener noreferrer"
        target="_blank"
        referrerPolicy="no-referrer"
        aria-label={t("open_link")}>
        <Icon name="external-link" />
      </a>
      <button
        type="button"
        className="c-button-pill"
        aria-label={t("scroll_to_top")}
        onClick={() => {
          if (scrollToActive) scrollToActive();
          else contentRef.current?.scrollTo({ top: 0, behavior: "smooth" });
        }}>
        <Icon name="arrow-up" />
      </button>
    </div>
  );

  return (
    <div
      id="col-item"
      className={classNames("d-flex flex-column w-100", {
        "vh-100": show !== "inline",
        "is-inline": show === "inline",
        "is-fullscreen": isFullscreen.value,
      })}
      style={{ minWidth: 0 }}>
      <div className="c-item-toolbar px-2 py-1 d-flex gap-1 align-items-center border-bottom">
        <Tooltip label={t("mark_starred")}>
          <button
            type="button"
            className="c-button-pill"
            aria-label={t("mark_starred")}
            onClick={() => itemList.item.toggle(item, "starred")}>
            <Icon name={item.status === "starred" ? "star-full" : "star"} />
          </button>
        </Tooltip>
        <Tooltip label={t("mark_unread")}>
          <button
            type="button"
            className="c-button-pill"
            aria-label={t("mark_unread")}
            onClick={() => itemList.item.toggle(item, "unread")}>
            <Icon name={item.status === "unread" ? "circle-full" : "circle"} />
          </button>
        </Tooltip>

        <Dropdown
          toggleClass="px-2"
          drop="center"
          title={t("appearance")}
          button={<Icon name="sliders" />}>
          <button
            type="button"
            className="c-dropdown-item w-100 text-start font-sans-serif"
            aria-pressed={themeFont === ""}
            onClick={e => {
              e.stopPropagation();
              settings.update({ theme_font: "" });
            }}>
            {t("sans_serif")}
          </button>
          <button
            type="button"
            className="c-dropdown-item w-100 text-start font-serif"
            aria-pressed={themeFont === "serif"}
            onClick={e => {
              e.stopPropagation();
              settings.update({ theme_font: "serif" });
            }}>
            {t("serif")}
          </button>
          <button
            type="button"
            className="c-dropdown-item w-100 text-start font-monospace"
            aria-pressed={themeFont === "monospace"}
            onClick={e => {
              e.stopPropagation();
              settings.update({ theme_font: "monospace" });
            }}>
            {t("monospace")}
          </button>
          <div className="d-flex align-items-center text-center">
            <button
              type="button"
              className="c-dropdown-item flex-fill"
              style={{ fontSize: "0.8rem", lineHeight: "1.5rem" }}
              onClick={e => {
                e.stopPropagation();
                resizeText(themeSize - 0.1);
              }}>
              A
            </button>
            <div className="flex-fill user-select-none">{themeSize.toFixed(1)}</div>
            <button
              type="button"
              className="c-dropdown-item flex-fill"
              style={{ fontSize: "1.2rem", lineHeight: "1.5rem" }}
              onClick={e => {
                e.stopPropagation();
                resizeText(themeSize + 0.1);
              }}>
              A
            </button>
          </div>
        </Dropdown>

        <Tooltip label={t("open_link")}>
          <a
            className="c-button-pill"
            href={item.link}
            rel="noopener noreferrer"
            target="_blank"
            referrerPolicy="no-referrer"
            aria-label={t("open_link")}>
            <Icon name="external-link" />
          </a>
        </Tooltip>

        <div className="flex-grow-1" />

        <Tooltip label={t("previous_article")}>
          <button
            type="button"
            className="c-button-pill"
            aria-label={t("previous_article")}
            onClick={() => itemList.navigate(-1)}
            disabled={!itemList.canPrev.value}>
            <Icon name="chevron-left" />
          </button>
        </Tooltip>
        <Tooltip label={t("next_article")}>
          <button
            type="button"
            className="c-button-pill"
            aria-label={t("next_article")}
            onClick={() => itemList.navigate(1)}
            disabled={!itemList.canNext.value}>
            <Icon name="chevron-right" />
          </button>
        </Tooltip>
        <Tooltip label={isFullscreen.value ? t("fullscreen_leave") : t("fullscreen_enter")}>
          <button
            type="button"
            className="c-button-pill c-fullscreen-toggle"
            aria-label={isFullscreen.value ? t("fullscreen_leave") : t("fullscreen_enter")}
            onClick={() => (isFullscreen.value = !isFullscreen.value)}>
            <Icon name={isFullscreen.value ? "fullscreen-exit" : "fullscreen"} />
          </button>
        </Tooltip>
        <Tooltip label={t("close_article")}>
          <button
            type="button"
            className="c-button-pill"
            aria-label={t("close_article")}
            onClick={() => (itemList.selectedId.value = null)}>
            <Icon name="x" />
          </button>
        </Tooltip>
      </div>

      <div className="content-body">
        <div
          ref={contentRef}
          className={classNames("content px-4 pt-3 pb-5 overflow-auto", {
            "font-sans-serif": themeFont === "",
            "font-serif": themeFont === "serif",
            "font-monospace": themeFont === "monospace",
          })}
          style={{ fontSize: `${themeSize}rem` }}>
          <div className="content-wrapper">
            <h1>
              <b>{item.title || t("untitled")}</b>
            </h1>
            <div className="text-muted">
              <div>
                <span
                  className="cursor-pointer"
                  onClick={() => feedId && settings.update({ feed: `feed:${feedId}` })}>
                  {feedTitle}
                </span>
              </div>
              <time>{dateTimeString(new Date(item.date), language)}</time>
            </div>
            <hr />
            <div>
              {contentImages.length > 0 && (
                <div>
                  {contentImages.map((media, idx) => (
                    <figure key={idx}>
                      <img src={media.url} loading="lazy" />
                      {media.description && <figcaption>{media.description}</figcaption>}
                    </figure>
                  ))}
                </div>
              )}
              {contentAudios.map((media, idx) => (
                <audio key={idx} className="w-100" controls src={media.url} />
              ))}
              {contentVideos.map((media, idx) => (
                <video key={idx} className="w-100" controls src={media.url} />
              ))}
            </div>
            {/* the server sanitizes the content of a single item (sanitizer.Sanitize) */}
            {/* nosemgrep: typescript.react.security.audit.react-dangerouslysetinnerhtml.react-dangerouslysetinnerhtml */}
            <div dangerouslySetInnerHTML={{ __html: item.content || "" }} />
          </div>
        </div>
        {show === "inline" && navbar}
      </div>
      {show !== "inline" && navbar}
    </div>
  );
}
