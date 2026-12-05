import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Checkbox } from "./checkbox.tsx";

const meta = {
  title: "Checkbox",
  component: Checkbox,
  tags: ["autodocs"],
} satisfies Meta<typeof Checkbox>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Unchecked: Story = {
  args: { label: "Include merged tickets", checked: false },
  parameters: why("one independent yes or no choice."),
};

export const Checked: Story = {
  args: { label: "Include merged tickets", checked: true },
  parameters: why("the chosen state of that same choice."),
};

export const HiddenLabel: Story = {
  args: { label: "select #12", checked: false, hideLabel: true },
  parameters: why("a bare box in a dense row, still named for a screen reader."),
};

export const Indeterminate: Story = {
  args: { label: "All files", checked: false, indeterminate: true },
  parameters: why("a parent choice whose children are only partly chosen."),
};
