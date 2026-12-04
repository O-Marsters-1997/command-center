import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Badge } from "./badge.tsx";
import { StatusDot } from "./status-dot.tsx";

const meta = {
  title: "Badge",
  component: Badge,
  tags: ["autodocs"],
} satisfies Meta<typeof Badge>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Running: Story = {
  args: { glyph: "running", children: <StatusDot word="running">Running</StatusDot> },
  parameters: why("a live session must read as in motion without colour alone."),
};

export const Done: Story = {
  args: { glyph: "done", children: <StatusDot word="done">Merged</StatusDot> },
  parameters: why("a finished state swaps the ring for a solid mark and a check."),
};

export const Failed: Story = {
  args: { glyph: "failed", children: <StatusDot word="failed">Refused: develop</StatusDot> },
  parameters: why("a refusal must stand out from the neutral badges beside it."),
};

export const Attention: Story = {
  args: { glyph: "attention", children: <StatusDot word="attention">Needs you</StatusDot> },
  parameters: why("a state that waits on the operator carries the accent tint."),
};

export const Outline: Story = {
  args: { variant: "outline", children: "generated" },
  parameters: why("a plain label such as a repo name needs a pill that reads as a tag, not a button."),
};

export const OutlineSoft: Story = {
  args: { variant: "outline", tone: "soft", children: "feature title" },
  parameters: why("an owner chip sits beside denser content and must recede."),
};

export const OutlineCompact: Story = {
  args: { variant: "outline", size: "compact", children: "step 3" },
  parameters: why("a card step is monospaced and must not out-weigh the card title."),
};

export const Flag: Story = {
  args: { variant: "flag", children: "auto" },
  parameters: why("a neutral fact about a row, such as that it runs automatically."),
};

export const Warning: Story = {
  args: { variant: "warning", title: "rule main", children: "protected" },
  parameters: why("a constraint the operator could trip over, such as a protected branch."),
};
