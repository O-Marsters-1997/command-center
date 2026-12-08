import { createSignal } from "solid-js";
import { Combobox as KCombobox } from "@kobalte/core/combobox";
import { Dialog as KDialog } from "@kobalte/core/dialog";
import type { GlyphWord } from "@cc/wire/plan.ts";
import { dialog } from "./dialog.tsx";
import { Icon, type IconName } from "./icon.tsx";
import { Kbd } from "./kbd.tsx";
import { StatusDot } from "./status-dot.tsx";

export type PaletteItem = { kind: string; glyph: GlyphWord; title: string; meta: string; path: string };
export type PaletteGroup = { label: string; entries: PaletteItem[] };

export type CommandPaletteProps = {
  open: boolean;
  groups: PaletteGroup[];
  onPick: (item: PaletteItem) => void;
  onClose: () => void;
};

const kindIcon: Record<string, IconName> = { feature: "activity", repo: "repo", page: "chev" };

/**
 * A search-and-pick overlay over grouped entries; the arrow keys move, Enter picks, Escape closes.
 * @primitive CommandPalette
 */
export function CommandPalette(props: CommandPaletteProps) {
  const slots = dialog();
  const [text, setText] = createSignal("", { name: "palette-text" });
  return (
    <KDialog
      open={props.open}
      onOpenChange={(open) => {
        if (!open) props.onClose();
      }}
    >
      <KDialog.Portal>
        <KDialog.Overlay class={slots.overlay()} />
        <KDialog.Content
          data-component="command-palette"
          class={slots.panel({ class: "w-[min(560px,calc(100vw-24px))]" })}
          aria-label="Command palette"
        >
          <KCombobox<PaletteItem, PaletteGroup>
            open
            triggerMode="manual"
            options={props.groups}
            optionValue="path"
            optionTextValue="title"
            optionLabel="title"
            optionGroupChildren="entries"
            placeholder="Search sessions, refs, repos and features"
            onInputChange={setText}
            onChange={(item) => item && props.onPick(item)}
            sectionComponent={(section) => (
              <KCombobox.Section class="px-2.5 pt-2 pb-1 text-xs text-meta">{section.section.rawValue.label}</KCombobox.Section>
            )}
            itemComponent={(entry) => (
              <KCombobox.Item
                item={entry.item}
                class="flex h-9 cursor-pointer items-center gap-2.5 rounded-sm px-2.5 text-sm outline-none data-highlighted:bg-selected"
              >
                {kindIcon[entry.item.rawValue.kind] ? (
                  <Icon name={kindIcon[entry.item.rawValue.kind]!} class="text-meta" />
                ) : (
                  <StatusDot word={entry.item.rawValue.glyph} />
                )}
                <KCombobox.ItemLabel class="min-w-0 truncate">{entry.item.rawValue.title}</KCombobox.ItemLabel>
                <span class="ml-auto font-mono text-xs whitespace-nowrap text-meta">{entry.item.rawValue.meta}</span>
              </KCombobox.Item>
            )}
          >
            <KCombobox.Control aria-label="Search" class="flex h-[52px] items-center gap-2.5 border-b border-border-soft px-4 text-meta">
              <Icon name="search" />
              <KCombobox.Input
                class="min-w-0 flex-1 border-0 bg-transparent text-md text-fg outline-none placeholder:text-meta"
                onKeyDown={(e) => {
                  const query = text().trim().toLowerCase();
                  if (e.key !== "Enter" || query === "" || e.currentTarget.hasAttribute("aria-activedescendant")) return;
                  const first = props.groups
                    .flatMap((group) => group.entries)
                    .find((item) => item.title.toLowerCase().includes(query));
                  if (!first) return;
                  e.preventDefault();
                  props.onPick(first);
                }}
              />
              <Kbd aria-hidden="true">Esc</Kbd>
            </KCombobox.Control>
            <KCombobox.Listbox class="m-0 max-h-[50vh] list-none overflow-y-auto p-1.5" />
          </KCombobox>
        </KDialog.Content>
      </KDialog.Portal>
    </KDialog>
  );
}
