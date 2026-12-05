import { createRoot, createSignal } from "solid-js";
import { rangeBetween, stepCursor, toggled, withAll, without } from "../lib/select";
import type { Selection } from "./select-dom";

export const [selected, setSelected] = createRoot(() => createSignal<string[]>([], { name: "tickets-selected" }));
export const [cursor, setCursor] = createRoot(() => createSignal<string | null>(null, { name: "tickets-cursor" }));

let anchor: string | null = null;

export function choose(url: string, on: boolean, order?: readonly string[]): void {
  const next =
    order && anchor !== null
      ? withAll(selected(), rangeBetween(order, anchor, url))
      : on
        ? withAll(selected(), [url])
        : without(selected(), [url]);
  setSelected(next);
  anchor = url;
  setCursor(url);
}

const listSelector = "#main #board [data-row][data-url]";
const rows = (doc: Document) => [...doc.querySelectorAll<HTMLElement>(listSelector)];
const rowUrl = (row: HTMLElement) => row.dataset.url ?? null;

export function initStoreSelection(doc: Document): Selection {
  const cursorRow = () => rows(doc).find((r) => rowUrl(r) === cursor());

  return {
    hasList: () => doc.querySelector(listSelector) !== null,
    hasSelection: () => selected().length > 0,
    moveCursor(step) {
      const all = rows(doc);
      const row =
        all[
          stepCursor(
            all.length,
            all.findIndex((r) => rowUrl(r) === cursor()),
            step,
          )
        ];
      setCursor(row ? rowUrl(row) : null);
      row?.scrollIntoView({ block: "nearest" });
    },
    toggleCursor() {
      const row = cursorRow();
      const url = row && rowUrl(row);
      if (!row || !url || row.dataset.selectable === undefined) return;
      setSelected(toggled(selected(), url));
      anchor = url;
    },
    openCursor() {
      const link = cursorRow()?.querySelector("a");
      link?.click();
      return link !== undefined && link !== null;
    },
    launch() {
      const link = doc.querySelector<HTMLAnchorElement>("[data-select-launch]");
      if (selected().length === 0 || !link) return false;
      link.click();
      return true;
    },
    clear() {
      setSelected([]);
    },
  };
}
