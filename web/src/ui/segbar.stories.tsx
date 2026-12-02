import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Segbar } from "./segbar.tsx";

const meta = {
  title: "Segbar",
  component: Segbar,
  tags: ["autodocs"],
} satisfies Meta<typeof Segbar>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Board: Story = {
  args: {
    segments: [
      { word: "attention", count: 2, title: "Needs you" },
      { word: "running", count: 3 },
      { word: "ready", count: 4 },
      { word: "blocked", count: 5 },
      { word: "done", count: 8 },
    ],
  },
  parameters: why("a feature's tickets by state, widest where the work is."),
};
