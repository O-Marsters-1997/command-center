import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Menu } from "./menu.tsx";

const meta = {
  title: "Menu",
  component: Menu,
  tags: ["autodocs"],
} satisfies Meta<typeof Menu>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Actions: Story = {
  args: {
    label: "Actions",
    items: [
      { label: "Retry", onSelect: () => {} },
      { label: "Kill", onSelect: () => {} },
    ],
  },
  parameters: why("a row's secondary verbs live behind one popover instead of a button each."),
};
