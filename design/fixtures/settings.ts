import type { SettingRow, SettingsPage, SettingsSection } from "../../packages/wire/src/view.ts";
import { loadPrototype, type Prototype } from "./prototype.ts";

type Loose = Record<string, any>;

const sections = new Set(["agents", "usage", "account"]);

const copy = {
  title: "Settings",
  back: "Back to app",
  search: "Search settings",
  search_crumb: "Search",
  result: ["setting", "settings"],
  empty_title: "Nothing matches",
  empty_hint: "Try a word from a setting’s name, like “model”, “agents” or “pause”.",
  clear: "Clear the search",
  undo: "Undo",
  undone: "Put back",
  gives: "config.toml gives",
  reset: "Reset",
} satisfies SettingsPage["copy"];

function row(r: Loose): SettingRow {
  const base = {
    key: r.id ?? r.label,
    control: "readonly",
    source: "owner",
    label: r.label,
    help: r.help ?? "",
    text: String(r.value ?? ""),
    number: null,
    on: null,
    pct: null,
    slider: false,
    min: 0,
    max: 0,
    unit: "",
    off: "",
    options: [],
    mono: false,
    default: "",
    can_reset: false,
    keywords: [],
  } satisfies SettingRow;
  switch (r.t) {
    case "select":
      return { ...base, control: "select", options: r.options };
    case "number":
      return { ...base, control: "number", number: r.value, min: r.min, max: r.max };
    case "range":
      return { ...base, control: "number", number: r.value, slider: true, min: r.min, max: r.max, unit: r.unit };
    case "meter":
      return { ...base, control: "meter", source: "live", pct: r.pct, text: r.value, unit: "%" };
    default:
      return { ...base, source: "live" };
  }
}

export function settingsViews(p: Prototype): Record<string, unknown> {
  const nav = p.VIEW.settings!.nav
    .map((g: Loose) => ({
      group: g.group,
      sections: g.items
        .filter((it: Loose) => sections.has(it.id))
        .map(
          (it: Loose): SettingsSection => ({
            id: it.id,
            label: it.label,
            icon: it.icon,
            groups: it.groups.map((grp: Loose) => ({
              title: grp.title,
              rows: grp.rows.filter((r: Loose) => r.t !== "button").map(row),
            })),
          }),
        ),
    }))
    .filter((g: Loose) => g.sections.length);

  return { "/settings": { copy, nav } satisfies SettingsPage };
}

if (import.meta.main) {
  const views = settingsViews(loadPrototype(["shell-data.js", "data/settings.js"]));
  console.log(JSON.stringify(Object.fromEntries(Object.entries(views).map(([path, body]) => [`/api${path}`, body]))));
}
