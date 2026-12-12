import { createSignal } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { why } from "../.storybook/why.ts";
import { Button } from "./button.tsx";
import { CommandPalette, type PaletteGroup } from "./command-palette.tsx";

const groups: PaletteGroup[] = [
  {
    label: "Sessions",
    entries: [
      { kind: "session", glyph: "running", title: "Reader primitives", meta: "#1585 · Reader", path: "/tickets/1585" },
      { kind: "session", glyph: "queued", title: "Repo detail", meta: "#1583 · Reader", path: "/tickets/1583" },
    ],
  },
  {
    label: "Features",
    entries: [{ kind: "feature", glyph: "", title: "Reader", meta: "feature", path: "/f/reader" }],
  },
  {
    label: "Repos",
    entries: [{ kind: "repo", glyph: "done", title: "command-center", meta: "main", path: "/repos/command-center" }],
  },
];

const meta = {
  title: "CommandPalette",
  component: CommandPalette,
  tags: ["autodocs"],
} satisfies Meta<typeof CommandPalette>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Search: Story = {
  args: { open: false, groups, onPick: () => {}, onClose: () => {} },
  parameters: why("jump to any ticket or repo from the keyboard without leaving the page."),
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button", { name: "Open palette" }));
    const input = await within(document.body).findByRole("combobox");
    await userEvent.type(input, "repo");
    await waitFor(() => expect(within(document.body).getAllByRole("option")).toHaveLength(1));
    await userEvent.keyboard("{ArrowDown}{Enter}");
    await waitFor(() => expect(within(document.body).queryByRole("combobox")).toBeNull());
  },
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

export const EnterPicksFirstMatch: Story = {
  ...Search,
  parameters: why("typing part of a name and pressing Enter lands on the first match without arrowing."),
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button", { name: "Open palette" }));
    const input = await within(document.body).findByRole("combobox");
    await userEvent.type(input, "repo{Enter}");
    await waitFor(() => expect(within(document.body).queryByRole("combobox")).toBeNull());
  },
};
