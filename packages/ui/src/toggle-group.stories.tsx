import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { ToggleGroup } from "./toggle-group.tsx";

const meta = {
  title: "ToggleGroup",
  component: ToggleGroup,
  tags: ["autodocs"],
} satisfies Meta<typeof ToggleGroup>;
export default meta;

type Story = StoryObj<typeof meta>;

export const DiffLayout: Story = {
  args: {
    label: "Diff layout",
    value: "unified",
    options: [
      { value: "unified", label: "Unified" },
      { value: "split", label: "Split" },
    ],
  },
  parameters: why("two or three views of the same data, one shown at a time."),
};
