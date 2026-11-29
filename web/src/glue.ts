import { initSidebar } from "./sidebar";
import { applyViewed, toggleViewed } from "./viewed";

export const maxLiveLines = 1000;

const railCookieName = "rail-closed";
const wideViewport = "(min-width: 760px)";

export function failureText(event: "responseError" | "sendError", status?: number): string {
  if (event === "sendError") return "Could not reach the server.";
  if (status === 503) return "The database is unreachable.";
  return `The server failed (${status ?? "no status"}). The cause is in its log.`;
}

export function ago(ms: number): string {
  const s = Math.max(0, Math.round(ms / 1000));
  if (s < 60) return `${s}s ago`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m${s % 60 ? `${s % 60}s` : ""} ago`;
  const h = Math.floor(m / 60);
  return `${h}h${m % 60 ? `${m % 60}m` : ""} ago`;
}

export function elapsed(ms: number): string {
  const s = Math.max(0, Math.round(ms / 1000));
  const m = Math.floor(s / 60);
  return m < 60 ? `${m}m${s % 60}s` : `${Math.floor(m / 60)}h${m % 60}m`;
}

export function railClosedCookie(cookie: string, key: string, open: boolean): string {
  const current = cookie
    .split("; ")
    .filter((c) => c.startsWith(`${railCookieName}=`))
    .flatMap((c) => decodeURIComponent(c.slice(railCookieName.length + 1)).split("|"))
    .filter((k) => k !== "" && k !== key);
  if (!open) current.push(key);
  return `${railCookieName}=${encodeURIComponent(current.join("|"))}; path=/; max-age=31536000; samesite=lax`;
}

export function scopeOf(href: string, origin: string): string {
  const q = new URL(href, origin).searchParams;
  const project = q.get("project");
  if (project) return `project=${project}`;
  const repo = q.get("repo");
  return repo ? `repo=${repo}` : "";
}

export function modifierLabel(text: string, apple: boolean): string {
  return apple ? text : text.replace("⌘", "Ctrl ");
}

export function whyOf(target: { closest(sel: string): { dataset: { why?: string } } | null }): string | undefined {
  return target.closest('[aria-disabled="true"][data-why]')?.dataset.why;
}

function showWhy(why: string): void {
  const toast = document.getElementById("toast");
  if (!toast) return;
  toast.textContent = why;
  toast.style.animation = "none";
  void toast.offsetWidth;
  toast.style.animation = "";
}

export function shouldHop(target: string | undefined, wide: boolean): boolean {
  return wide && target !== undefined && target !== "";
}

export function nextTab(current: number, count: number, key: string): number | null {
  switch (key) {
    case "ArrowRight":
      return (current + 1) % count;
    case "ArrowLeft":
      return (current - 1 + count) % count;
    case "Home":
      return 0;
    case "End":
      return count - 1;
    default:
      return null;
  }
}

function selectTab(tab: HTMLElement): void {
  const list = tab.closest("[data-tabs]");
  if (!list) return;
  for (const other of list.querySelectorAll<HTMLElement>("[role=tab]")) {
    const on = other === tab;
    other.setAttribute("aria-selected", String(on));
    other.tabIndex = on ? 0 : -1;
    const panel = document.getElementById(other.dataset.tab ?? "");
    if (panel) panel.hidden = !on;
  }
  tab.focus();
}

function setTreeOpen(open: boolean): void {
  document.getElementById("changes-tree")?.toggleAttribute("data-open", open);
  for (const btn of document.querySelectorAll("button[data-toggle-tree]")) {
    btn.setAttribute("aria-expanded", String(open));
  }
}

function applyAllViewed(): void {
  for (const root of document.querySelectorAll<HTMLElement>("[data-changes]")) applyViewed(root);
}

function show(text: string): void {
  const flash = document.getElementById("flash");
  if (!flash) return;
  const message = document.createElement("p");
  message.className = "banner ribbon";
  message.dataset.glyph = "failed";
  message.textContent = text;
  flash.replaceChildren(message);
}

function tickTimes(): void {
  const now = Date.now();
  for (const el of document.querySelectorAll<HTMLTimeElement>("time[datetime]")) {
    const at = Date.parse(el.dateTime);
    if (!Number.isNaN(at)) el.textContent = ago(now - at);
  }
}

function tickStarted(): void {
  const now = Date.now();
  for (const el of document.querySelectorAll<HTMLElement>("[data-started]")) {
    const at = Date.parse(el.dataset.started ?? "");
    if (!Number.isNaN(at)) el.textContent = elapsed(now - at);
  }
}

function closeScopeMenu(): void {
  const here = scopeOf(location.href, location.origin);
  for (const d of document.querySelectorAll<HTMLDetailsElement>("details[data-scope-menu]")) {
    d.open = false;
    for (const a of d.querySelectorAll("a[href]")) {
      const current = scopeOf(a.getAttribute("href") ?? "", location.origin) === here;
      if (current) {
        const summary = d.querySelector("summary");
        if (summary) summary.innerHTML = a.innerHTML;
        a.setAttribute("aria-current", "true");
      } else {
        a.removeAttribute("aria-current");
      }
    }
  }
}

const hopChecked = new WeakSet<Element>();

function hop(): void {
  const main = document.getElementById("main");
  if (!main || hopChecked.has(main)) return;
  hopChecked.add(main);
  const target = main.dataset.desktopTarget;
  if (target && shouldHop(target, matchMedia(wideViewport).matches)) location.replace(target);
}

function relabelModifiers(): void {
  const apple = /Mac|iPhone|iPad/.test(navigator.platform);
  if (apple) return;
  for (const k of document.querySelectorAll("#key-sheet kbd, .rail-search-wrap kbd")) {
    k.textContent = modifierLabel(k.textContent ?? "", apple);
  }
}

function eventElement(e: Event): Element | null {
  return e.target instanceof Element ? e.target : null;
}

type AttributeHolder = {
  getAttribute(name: string): string | null;
  setAttribute(name: string, value: string): void;
  removeAttribute(name: string): void;
};

export function carryResponseAttributes(from: AttributeHolder, to: AttributeHolder): void {
  for (const attr of ["hx-target", "hx-swap"]) {
    const value = from.getAttribute(attr);
    if (value === null) to.removeAttribute(attr);
    else to.setAttribute(attr, value);
  }
}

function openConfirm(button: HTMLButtonElement): void {
  const dialog = document.getElementById("confirm-dialog");
  const form = dialog?.querySelector("form");
  if (!(dialog instanceof HTMLDialogElement) || !form || !button.form) return;
  for (const old of form.querySelectorAll("input")) old.remove();
  const fields = [...new FormData(button.form), ["verb", button.value]];
  for (const [name, value] of fields) {
    const input = document.createElement("input");
    input.type = "hidden";
    input.name = String(name);
    input.value = String(value);
    form.append(input);
  }
  carryResponseAttributes(button.form, form);
  const title = dialog.querySelector("#confirm-title");
  if (title) title.textContent = button.value;
  const text = dialog.querySelector("[data-confirm-text]");
  if (text) text.textContent = button.dataset.confirm ?? "";
  dialog.showModal();
}

function askForNote(): void {
  const tab = document.getElementById("request-tab-prompt");
  if (tab) selectTab(tab);
  document.getElementById("request-note")?.focus();
}

function initGlue(): void {
  document.addEventListener("htmx:responseError", (e) => {
    const detail = e instanceof CustomEvent ? e.detail : undefined;
    show(failureText("responseError", detail?.xhr?.status));
  });
  document.addEventListener("htmx:sendError", () => show(failureText("sendError")));

  document.addEventListener("htmx:beforeRequest", (e) => {
    const el = eventElement(e);
    if (el instanceof HTMLFormElement) el.setAttribute("aria-busy", "true");
  });
  document.addEventListener("htmx:afterRequest", (e) => {
    const el = eventElement(e);
    if (!(el instanceof HTMLFormElement)) return;
    el.removeAttribute("aria-busy");
    const detail = e instanceof CustomEvent ? e.detail : undefined;
    if (detail?.successful && el.hasAttribute("data-reset-on-success")) el.reset();
    if (detail?.successful && el.hasAttribute("data-close-on-success")) el.closest("dialog")?.close();
  });

  document.addEventListener("htmx:oobBeforeSwap", (e) => {
    const target = e instanceof CustomEvent ? e.detail?.target : undefined;
    if (target instanceof HTMLDialogElement && target.open) e.preventDefault();
  });

  document.addEventListener("click", (e) => {
    const confirmButton = eventElement(e)?.closest<HTMLButtonElement>("button[data-confirm]");
    if (confirmButton) {
      e.preventDefault();
      openConfirm(confirmButton);
    }
    const trigger = eventElement(e)?.closest("[data-show-modal]");
    const dialog = trigger && document.getElementById(trigger.getAttribute("data-show-modal") ?? "");
    if (dialog instanceof HTMLDialogElement && !dialog.open) dialog.showModal();
    eventElement(e)?.closest("[data-close-modal]")?.closest("dialog")?.close();

    if (eventElement(e)?.closest("button[data-send][aria-disabled=true]")) askForNote();

    const origin = eventElement(e);
    const why = origin ? whyOf(origin) : undefined;
    if (why) showWhy(why);

    const tab = eventElement(e)?.closest<HTMLElement>("[role=tab][data-tab]");
    if (tab) selectTab(tab);

    const toggle = eventElement(e)?.closest("[data-toggle-tree]");
    if (toggle) setTreeOpen(!document.getElementById("changes-tree")?.hasAttribute("data-open"));
    else if (eventElement(e)?.closest("#changes-tree a")) setTreeOpen(false);

    const copy = eventElement(e)?.closest<HTMLElement>("[data-copy-path]");
    if (copy) {
      e.preventDefault();
      void navigator.clipboard?.writeText(copy.dataset.copyPath ?? "");
    }
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") setTreeOpen(false);
  });

  document.addEventListener("keydown", (e) => {
    const tab = eventElement(e)?.closest<HTMLElement>("[role=tab][data-tab]");
    const tabs = tab?.closest("[data-tabs]")?.querySelectorAll<HTMLElement>("[role=tab]");
    if (!tab || !tabs) return;
    const next = nextTab([...tabs].indexOf(tab), tabs.length, e.key);
    const target = next === null ? undefined : tabs[next];
    if (!target) return;
    e.preventDefault();
    selectTab(target);
  });

  document.addEventListener("keydown", (e) => {
    if (e.key !== "Enter" || !(e.metaKey || e.ctrlKey)) return;
    const form = eventElement(e)?.closest("form[data-submit-on-mod-enter]");
    if (form instanceof HTMLFormElement) {
      e.preventDefault();
      if (form.querySelector("button[data-send][aria-disabled=true]")) askForNote();
      else form.requestSubmit();
    }
  });

  document.addEventListener(
    "toggle",
    (e) => {
      const el = eventElement(e);
      if (!(el instanceof HTMLDetailsElement) || !el.dataset.railKey || el.hasAttribute("data-rail-forced")) return;
      document.cookie = railClosedCookie(document.cookie, el.dataset.railKey, el.open);
    },
    true,
  );

  document.addEventListener("htmx:sseMessage", (e) => {
    const pre = eventElement(e);
    while (pre && pre.childElementCount > maxLiveLines) pre.firstElementChild?.remove();
  });

  for (const name of ["htmx:pushedIntoHistory", "htmx:historyRestore"]) {
    document.addEventListener(name, closeScopeMenu);
  }
  document.addEventListener("htmx:afterSwap", tickStarted);
  document.addEventListener("htmx:afterSettle", hop);
  document.addEventListener("htmx:afterSettle", applyAllViewed);
  document.addEventListener("change", (e) => {
    const box = eventElement(e);
    const root = box?.closest<HTMLElement>("[data-changes]");
    const file = box?.closest<HTMLElement>("[data-file]");
    if (!(box instanceof HTMLInputElement) || !box.hasAttribute("data-viewed") || !root || !file) return;
    toggleViewed(root, file.dataset.file ?? "", box.checked);
  });
  applyAllViewed();
  initSidebar(document);

  setInterval(tickTimes, 1000);
  setInterval(tickStarted, 1000);
  relabelModifiers();
  hop();
}

if (typeof document !== "undefined") initGlue();
