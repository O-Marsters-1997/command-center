import { For } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Icon } from "./icon.tsx";

const meta = {
  title: "Icon",
  component: Icon,
  tags: ["autodocs"],
} satisfies Meta<typeof Icon>;
export default meta;

type Story = StoryObj<typeof meta>;

const names = ["chev", "x", "broom", "search", "panel", "term", "plus", "zap", "inbox", "chart", "repo", "home", "activity", "keys"] as const;

export const All: Story = {
  args: { name: "chev" },
  parameters: why("the whole icon set side by side, to spot a missing or mismatched glyph."),
  render: () => (
    <div class="flex gap-3">
      <For each={names}>{(name) => <Icon name={name} />}</For>
    </div>
  ),
};
