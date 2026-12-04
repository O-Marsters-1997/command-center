import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Tooltip } from "./tooltip.tsx";

const meta = {
  title: "Tooltip",
  component: Tooltip,
  tags: ["autodocs"],
} satisfies Meta<typeof Tooltip>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Hint: Story = {
  args: { content: "Time in this stage", children: <span class="font-mono text-xs">4h</span> },
  parameters: why("a bare figure needs a label, and a native title never opens for keyboard users."),
};
