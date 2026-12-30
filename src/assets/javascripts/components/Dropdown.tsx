import { useState, useRef, useEffect, useCallback } from "preact/hooks";
import type { ComponentChildren, Ref } from "preact";
import Tooltip from "./Tooltip";

export interface DropdownHandle {
  hide: () => void;
}

interface DropdownProps {
  button: ComponentChildren;
  toggleClass: string;
  drop: "start" | "end" | "center";
  title: string;
  children: ComponentChildren;
  ref?: Ref<DropdownHandle>;
}

export default function Dropdown({
  button,
  toggleClass,
  drop,
  title,
  children,
  ref,
}: DropdownProps) {
  const [open, setOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  const hide = useCallback(() => setOpen(false), []);
  const toggle = useCallback(() => setOpen(prev => !prev), []);

  if (ref) {
    if (typeof ref === "function") {
      ref({ hide });
    } else {
      (ref as { current: DropdownHandle | null }).current = { hide };
    }
  }

  useEffect(() => {
    if (!open) return;

    const clickHandler = (e: MouseEvent) => {
      const target = e.target as HTMLElement;
      const menu = menuRef.current;
      if (!menu || !menu.contains(target)) {
        hide();
      } else if (target.closest(".c-dropdown-item") !== null && target.closest("select") === null) {
        hide();
      }
    };

    document.addEventListener("click", clickHandler);
    return () => document.removeEventListener("click", clickHandler);
  }, [open, hide]);

  const menuCls = `c-dropdown position-absolute top-100 z-1 ${
    drop === "center" ? "start-50 translate-middle-x" : drop === "end" ? "end-0" : "start-0"
  }`;

  return (
    <div className="position-relative d-inline-flex flex-column">
      <Tooltip label={title}>
        <button
          type="button"
          className={`c-button-pill ${toggleClass}`}
          onClick={toggle}
          aria-label={title}>
          {button}
        </button>
      </Tooltip>
      {open && (
        <div ref={menuRef} className={menuCls}>
          {children}
        </div>
      )}
    </div>
  );
}
