import { createSignal } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Button } from "./button.tsx";
import { CommandPalette, type PaletteItem } from "./command-palette.tsx";

const items: PaletteItem[] = [
  { kind: "ticket", glyph: "running", title: "Reader primitives", meta: "#1585", path: "/tickets/1585" },
  { kind: "ticket", glyph: "ready", title: "Repo detail", meta: "#1583", path: "/tickets/1583" },
  { kind: "repo", glyph: "done", title: "command-center", meta: "main", path: "/repos/command-center" },
];

const meta = {
  title: "CommandPalette",
  component: CommandPalette,
  tags: ["autodocs"],
} satisfies Meta<typeof CommandPalette>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Search: Story = {
  args: { open: false, items, onPick: () => {}, onClose: () => {} },
  parameters: why("jump to any ticket or repo from the keyboard without leaving the page."),
  render: (args) => {
    const [open, setOpen] = createSignal(false, { name: "palette-open" });
    return (
      <>
        <Button onClick={() => setOpen(true)}>Open palette</Button>
        <CommandPalette {...args} open={open()} onPick={() => setOpen(false)} onClose={() => setOpen(false)} />
      </>
    );
  },
};
