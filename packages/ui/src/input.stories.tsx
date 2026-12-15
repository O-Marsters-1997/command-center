import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Input } from "./input.tsx";

const meta = {
  title: "Input",
  component: Input,
  tags: ["autodocs"],
} satisfies Meta<typeof Input>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { "aria-label": "Project name", placeholder: "project name" },
  parameters: why("a short free-text value, such as a name, that the operator types."),
};

export const Filled: Story = {
  args: { "aria-label": "Project name", value: "command-center" },
  parameters: why("an existing value the operator edits in place."),
};

export const Slider: Story = {
  args: { "aria-label": "Pause launching at", type: "range", min: 0, max: 100, value: "80" },
  parameters: why("a whole number inside a known range, such as a percentage limit."),
};

export const Disabled: Story = {
  args: { "aria-label": "Project name", value: "command-center", disabled: true },
  parameters: why("a value that is shown but cannot change right now."),
};
