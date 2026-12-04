import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Skeleton } from "./skeleton.tsx";

const meta = {
  title: "Skeleton",
  component: Skeleton,
  tags: ["autodocs"],
} satisfies Meta<typeof Skeleton>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { label: "Loading tickets" },
  parameters: why("a view is fetching, and the layout should not jump when it arrives."),
};

export const Narrow: Story = {
  args: { label: "Loading chart", class: "w-32" },
  parameters: why("a small region loads, so its placeholder matches its width."),
};
