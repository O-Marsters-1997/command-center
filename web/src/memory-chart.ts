import { brushSpan, move, settleMs, spanPath } from "./memory-chart-logic";

const barSelector = "a[data-from]";

let selected: number | null = null;
let timer: ReturnType<typeof setTimeout> | undefined;
let busy = false;
const backlog: (-1 | 1)[] = [];

function bars(): HTMLAnchorElement[] {
  return [...document.querySelectorAll<HTMLAnchorElement>(`#mem ${barSelector}`)];
}

function highlight(list: HTMLAnchorElement[], index: number): void {
  list.forEach((bar, i) => {
    if (i === index) bar.setAttribute("aria-current", "true");
    else bar.removeAttribute("aria-current");
  });
}

function pathOf(bar: HTMLAnchorElement): string {
  return bar.getAttribute("href") ?? "";
}

function load(path: string): void {
  clearTimeout(timer);
  busy = true;
  const done = (): void => {
    busy = false;
    selected = null;
    drain();
  };
  const htmx = window.htmx;
  if (!htmx) {
    window.location.assign(path);
    return;
  }
  htmx
    .ajax("GET", path, { target: "#mem", select: "#mem", swap: "outerHTML" })
    .then(() => history.pushState({}, "", path))
    .then(done, (err: unknown) => {
      done();
      throw err;
    });
}

function settle(path: string): void {
  clearTimeout(timer);
  timer = setTimeout(() => load(path), settleMs);
}

function step(dir: -1 | 1): void {
  const section = document.getElementById("mem");
  const list = bars();
  if (!section || list.length === 0) return;
  selected ??= list.findIndex((bar) => bar.getAttribute("aria-current") === "true");
  const m = move(Math.max(selected, 0), dir, list.length);
  if (m.kind === "select") {
    selected = m.index;
    highlight(list, selected);
    settle(pathOf(list[m.index] as HTMLAnchorElement));
    return;
  }
  const panPath = section.dataset[m.dir < 0 ? "panPrev" : "panNext"];
  if (!panPath) return;
  busy = true;
  settle(panPath);
}

function drain(): void {
  while (!busy) {
    const dir = backlog.shift();
    if (dir === undefined) return;
    step(dir);
  }
}

function press(dir: -1 | 1): void {
  backlog.push(dir);
  drain();
}

function isField(el: EventTarget | null): boolean {
  return el instanceof HTMLElement && (el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName));
}

document.addEventListener("keydown", (e) => {
  const dir = e.key === "ArrowLeft" ? -1 : e.key === "ArrowRight" ? 1 : 0;
  if (dir === 0 || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey || isField(e.target)) return;
  if (!document.getElementById("mem") || bars().length === 0) return;
  e.preventDefault();
  press(dir);
});

document.addEventListener("htmx:afterSwap", () => {
  if (selected !== null) highlight(bars(), selected);
});

let dragFrom: HTMLAnchorElement | null = null;

function barUnder(e: PointerEvent): HTMLAnchorElement | null {
  return e.target instanceof Element ? e.target.closest<HTMLAnchorElement>(`#mem ${barSelector}`) : null;
}

document.addEventListener("pointerdown", (e) => {
  dragFrom = e.pointerType === "touch" || e.button !== 0 ? null : barUnder(e);
});

document.addEventListener("pointercancel", () => {
  dragFrom = null;
});

document.addEventListener("pointerup", (e) => {
  const start = dragFrom;
  dragFrom = null;
  const end = barUnder(e);
  if (!start || !end || start === end) return;
  const list = bars();
  const spans = list.map((bar) => ({ from: Number(bar.dataset.from), to: Number(bar.dataset.to) }));
  const [i, j] = [list.indexOf(start), list.indexOf(end)];
  if (i < 0 || j < 0) return;
  const span = brushSpan(spans, i, j);
  const section = document.getElementById("mem");
  if (section?.dataset.from === String(span.from) && section.dataset.to === String(span.to)) return;
  load(spanPath(location.pathname, location.search, span));
});
