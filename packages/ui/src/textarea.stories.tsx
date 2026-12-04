import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Textarea } from "./textarea.tsx";

const meta = {
  title: "Textarea",
  component: Textarea,
  tags: ["autodocs"],
} satisfies Meta<typeof Textarea>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { "aria-label": "Comment", placeholder: "Leave a comment for the agent" },
  parameters: why("a prompt or comment long enough to need several lines."),
};

export const Filled: Story = {
  args: { "aria-label": "Prompt", rows: 4, value: "Fix the flaky retry test.\nKeep the diff small." },
  parameters: why("a draft the operator edits before sending."),
};
