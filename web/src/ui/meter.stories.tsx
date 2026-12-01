import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Meter } from "./meter.tsx";

const meta = {
  title: "Meter",
  component: Meter,
  tags: ["autodocs"],
} satisfies Meta<typeof Meter>;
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
