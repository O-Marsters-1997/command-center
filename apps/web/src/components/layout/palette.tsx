import { useLocation, useNavigate } from "@solidjs/router";
import { createMemo, Errored, Loading, snapshot } from "solid-js";
import { CommandPalette, type PaletteItem } from "@cc/ui/command-palette.tsx";
import type { Palette } from "@cc/wire/view.ts";
import { useView } from "../../api/views.ts";
import { palettePath } from "./rail-state.ts";

const paletteKey = (entry: { kind?: string; path?: string }) => `${entry.kind}:${entry.path}`;

function Entries(props: { open: boolean; onClose: () => void }) {
  const location = useLocation();
  const navigate = useNavigate();
  const view = useView<Palette>(() => palettePath(`${location.pathname}${location.search}`), paletteKey);
  const items = createMemo(() => snapshot(view.entries) as PaletteItem[], { name: "palette-items" });
  return (
    <CommandPalette
      open={props.open}
      items={items()}
      onPick={(item) => {
        props.onClose();
        navigate(item.path);
      }}
      onClose={props.onClose}
    />
  );
}

export function PaletteMount(props: { open: boolean; onClose: () => void }) {
  return (
    <Errored fallback={null}>
      <Loading>
        <Entries open={props.open} onClose={props.onClose} />
      </Loading>
    </Errored>
  );
}
