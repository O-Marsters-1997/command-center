import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Chip } from "./chip.tsx";
import { Icon } from "./icon.tsx";

const meta = {
  title: "Chip",
  component: Chip,
  tags: ["autodocs"],
} satisfies Meta<typeof Chip>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { children: ["Opus", <Icon name="down" />] },
  parameters: why("a composer setting that opens a menu must sit quietly beside the send button."),
};

export const Expanded: Story = {
  args: { expanded: true, children: ["Opus", <Icon name="down" />] },
  parameters: why("an open menu's trigger stays tinted so the operator sees what it belongs to."),
};
