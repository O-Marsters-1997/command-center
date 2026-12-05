import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { IconButton } from "./icon-button.tsx";

const meta = {
  title: "IconButton",
  component: IconButton,
  tags: ["autodocs"],
} satisfies Meta<typeof IconButton>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { icon: "panel", label: "Details" },
  parameters: why("a bar control whose icon is familiar enough to carry no label, like the details toggle."),
};
