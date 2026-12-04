import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { EmptyState } from "./empty-state.tsx";

const meta = {
  title: "EmptyState",
  component: EmptyState,
  tags: ["autodocs"],
} satisfies Meta<typeof EmptyState>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { children: "No parked runs in the last 30 days" },
  parameters: why("an empty result says so, and is not mistaken for a load still running."),
};
