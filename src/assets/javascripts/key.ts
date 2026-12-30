export interface KeyActions {
  enabled: () => boolean;
  openItemLink: () => void;
  toggleItemRead: () => void;
  toggleItemStarred: () => void;
  markAllRead: () => void;
  nextItem: () => void;
  prevItem: () => void;
  nextFeed: () => void;
  prevFeed: () => void;
  closeItem: () => void;
  showShortcuts: () => void;
  showAll: () => void;
  showUnread: () => void;
  showStarred: () => void;
  scrollForward: () => void;
  scrollBackward: () => void;
}

export function setupKeybindings(actionsRef: { current: KeyActions }) {
  const focusSearch = () => {
    document.getElementById("searchbar")?.focus();
  };

  const run = (name: Exclude<keyof KeyActions, "enabled">) => () => actionsRef.current[name]();

  const keybindings: Record<string, () => void> = {
    o: run("openItemLink"),
    r: run("toggleItemRead"),
    R: run("markAllRead"),
    s: run("toggleItemStarred"),
    "/": focusSearch,
    j: run("nextItem"),
    k: run("prevItem"),
    l: run("nextFeed"),
    h: run("prevFeed"),
    f: run("scrollForward"),
    b: run("scrollBackward"),
    q: run("closeItem"),
    "?": run("showShortcuts"),
    "1": run("showUnread"),
    "2": run("showStarred"),
    "3": run("showAll"),
  };

  const codebindings: Record<string, () => void> = {
    KeyO: run("openItemLink"),
    KeyS: run("toggleItemStarred"),
    Slash: focusSearch,
    KeyJ: run("nextItem"),
    KeyK: run("prevItem"),
    KeyL: run("nextFeed"),
    KeyH: run("prevFeed"),
    KeyF: run("scrollForward"),
    KeyB: run("scrollBackward"),
    KeyQ: run("closeItem"),
    Digit1: run("showUnread"),
    Digit2: run("showStarred"),
    Digit3: run("showAll"),
  };

  function isTextBox(element: Element) {
    const tagName = element.tagName.toLowerCase();
    // Input elements that aren't text
    const inputBlocklist = [
      "button",
      "checkbox",
      "color",
      "file",
      "hidden",
      "image",
      "radio",
      "range",
      "reset",
      "submit",
    ];

    return (
      tagName === "textarea" ||
      (tagName === "input" &&
        inputBlocklist.indexOf(element.getAttribute("type")?.toLowerCase() || "") === -1)
    );
  }

  const handler = (event: KeyboardEvent) => {
    if (!actionsRef.current.enabled()) return;
    if (isTextBox(event.target as Element) || event.metaKey || event.ctrlKey || event.altKey) {
      return;
    }
    // layouts without Latin letters find "r" and "R" by the key's position
    const otherLayoutR = event.code === "KeyR" && event.key.length === 1 && !/\p{Script=Latin}/u.test(event.key);
    const keybindFunction =
      keybindings[event.key] ||
      (otherLayoutR ? keybindings[event.shiftKey ? "R" : "r"] : codebindings[event.code]);
    if (keybindFunction) {
      event.preventDefault();
      keybindFunction();
    }
  };

  document.addEventListener("keydown", handler);
  return () => document.removeEventListener("keydown", handler);
}
