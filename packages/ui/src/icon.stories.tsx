import { For } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Icon, iconNames } from "./icon.tsx";

const meta = {
  title: "Icon",
  component: Icon,
  tags: ["autodocs"],
} satisfies Meta<typeof Icon>;
export default meta;

type Story = StoryObj<typeof meta>;

export const All: Story = {
  args: { name: "chev" },
  parameters: why("the whole icon set side by side, to spot a missing or mismatched glyph."),
  render: () => (
    <div class="flex gap-3">
      <For each={iconNames}>{(name) => <Icon name={name} />}</For>
    </div>
  ),
};
