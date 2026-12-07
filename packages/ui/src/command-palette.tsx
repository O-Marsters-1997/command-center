import { createSignal } from "solid-js";
import { Combobox as KCombobox } from "@kobalte/core/combobox";
import { Dialog as KDialog } from "@kobalte/core/dialog";
import type { GlyphWord } from "@cc/wire/plan.ts";
import { dialog } from "./dialog.tsx";
import { StatusDot } from "./status-dot.tsx";

export type PaletteItem = { kind: string; glyph: GlyphWord; title: string; meta: string; path: string };

export type CommandPaletteProps = {
  open: boolean;
  items: PaletteItem[];
  onPick: (item: PaletteItem) => void;
  onClose: () => void;
};

/**
 * A search-and-pick overlay over entries; the arrow keys move, Enter picks, Escape closes.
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
        <KDialog.Content data-component="command-palette" class={slots.panel()} aria-label="Command palette">
          <KCombobox<PaletteItem>
            open
            triggerMode="manual"
            options={props.items}
            optionValue="path"
            optionTextValue="title"
            optionLabel="title"
            placeholder="Search"
            onInputChange={setText}
            onChange={(item) => item && props.onPick(item)}
            itemComponent={(entry) => (
              <KCombobox.Item
                item={entry.item}
                class="flex min-h-9 cursor-pointer items-center gap-2 px-[18px] text-sm outline-none data-highlighted:bg-surface-2"
              >
                <StatusDot word={entry.item.rawValue.glyph} />
                <KCombobox.ItemLabel class="min-w-0 flex-1 truncate">{entry.item.rawValue.title}</KCombobox.ItemLabel>
                <span class="text-xs text-muted">{entry.item.rawValue.kind}</span>
                <span class="font-mono text-xs text-meta">{entry.item.rawValue.meta}</span>
              </KCombobox.Item>
            )}
          >
            <KCombobox.Control aria-label="Search">
              <KCombobox.Input
                class="box-border h-11 w-full border-0 border-b border-border bg-transparent px-[18px] text-md outline-none"
                onKeyDown={(e) => {
                  const query = text().trim().toLowerCase();
                  if (e.key !== "Enter" || query === "" || e.currentTarget.hasAttribute("aria-activedescendant")) return;
                  const first = props.items.find((item) => item.title.toLowerCase().includes(query));
                  if (!first) return;
                  e.preventDefault();
                  props.onPick(first);
                }}
              />
            </KCombobox.Control>
            <KCombobox.Listbox class="m-0 max-h-[56vh] list-none overflow-y-auto p-0" />
          </KCombobox>
        </KDialog.Content>
      </KDialog.Portal>
    </KDialog>
  );
}
