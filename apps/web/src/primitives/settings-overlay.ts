import { createRoot, createSignal } from "solid-js";

const [pushed, setPushed] = createRoot(() => createSignal(false, { name: "settings-pushed" }));
const [pushedSearch, setPushedSearch] = createRoot(() => createSignal("", { name: "settings-pushed-search" }));

export const settingsPushed = pushed;
export const settingsSearch = pushedSearch;

export function openSettings(search = "") {
  window.history.pushState(null, "", `/settings${search}`);
  setPushedSearch(search);
  setPushed(true);
}

export function goSettings(search: string) {
  window.history.replaceState(window.history.state, "", `/settings${search}`);
  setPushedSearch(search);
}

export function closeSettings() {
  if (pushed()) window.history.back();
}

export function watchSettings() {
  const onPop = () => {
    if (window.location.pathname !== "/settings") setPushed(false);
  };
  const onClick = (e: MouseEvent) => {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    const a = e.target instanceof Element ? e.target.closest("a") : null;
    if (!a || a.target || a.origin !== window.location.origin || a.pathname !== "/settings") return;
    if (window.location.pathname === "/settings") return;
    e.preventDefault();
    openSettings(a.search);
  };
  window.addEventListener("popstate", onPop);
  document.addEventListener("click", onClick, true);
  return () => {
    window.removeEventListener("popstate", onPop);
    document.removeEventListener("click", onClick, true);
  };
}
