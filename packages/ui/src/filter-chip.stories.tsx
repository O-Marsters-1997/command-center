import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { FilterChip } from "./filter-chip.tsx";

const meta = {
  title: "FilterChip",
  component: FilterChip,
  tags: ["autodocs"],
} satisfies Meta<typeof FilterChip>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Off: Story = {
  args: { pressed: false, count: "4", children: "Needs you" },
  parameters: why("a filter that is not narrowing the list yet shows its count only."),
};

export const On: Story = {
  args: { pressed: true, count: "4", children: "Needs you" },
  parameters: why("an active filter must read as selected without relying on colour."),
};

export const NoCount: Story = {
  args: { pressed: false, children: "All" },
  parameters: why("a filter with no meaningful count renders its label alone."),
};
