import { useLocation, useNavigate } from "@solidjs/router";
import { createMemo, snapshot } from "solid-js";
import { CommandPalette, type PaletteGroup } from "@cc/ui/command-palette.tsx";
import type { Palette } from "@cc/wire/view.ts";
import { useView } from "../../api/views.ts";
import { palettePath } from "./rail-state.ts";
import { ViewBoundary } from "./view-boundary.tsx";

const paletteKey = (entry: { label?: string; kind?: string; path?: string }) => entry.label ?? `${entry.kind}:${entry.path}`;

function Entries(props: { open: boolean; onClose: () => void }) {
  const location = useLocation();
  const navigate = useNavigate();
  const view = useView<Palette>(() => palettePath(`${location.pathname}${location.search}`), paletteKey);
  const groups = createMemo(() => snapshot(view.groups) as PaletteGroup[], { name: "palette-groups" });
  return (
    <CommandPalette
      open={props.open}
      groups={groups()}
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
    <ViewBoundary label="Search" compact>
      <Entries open={props.open} onClose={props.onClose} />
    </ViewBoundary>
  );
}
