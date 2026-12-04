import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Progress } from "./progress.tsx";

const meta = {
  title: "Progress",
  component: Progress,
  tags: ["autodocs"],
} satisfies Meta<typeof Progress>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Running: Story = {
  args: { word: "running", percent: 60, label: "Context used" },
  parameters: why("live usage of a bounded resource, such as context."),
};

export const Stale: Story = {
  args: { word: "attention", percent: 85, label: "Context used", stale: true },
  parameters: why("a reading that has stopped updating must not look current."),
};

export const Segmented: Story = {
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
