import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Select } from "./select.tsx";

const meta = {
  title: "Select",
  component: Select,
  tags: ["autodocs"],
  args: {
    label: "Model",
    options: [
      { value: "opus", label: "opus" },
      { value: "sonnet", label: "sonnet" },
      { value: "haiku", label: "haiku" },
    ],
  },
} satisfies Meta<typeof Select>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  parameters: why("one choice from a short list that a filter or form submits."),
};

export const Chosen: Story = {
  args: { value: "sonnet" },
  parameters: why("the form already holds a value, so the control opens on it."),
};

export const Bare: Story = {
  args: { variant: "bare", label: "Effort" },
  parameters: why("a picker inside a composer bar, where a bordered field would crowd the prompt."),
};

export const Chip: Story = {
  args: { variant: "chip", label: "Model", value: "opus", title: "Model for the next run", valueSuffix: " effort" },
  parameters: why("the composer's model and effort pickers: quiet text that only grounds on hover or open."),
};
