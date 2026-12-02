import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Badge } from "./badge.tsx";
import { Glyph } from "./glyph.tsx";

const meta = {
  title: "Badge",
  component: Badge,
  tags: ["autodocs"],
} satisfies Meta<typeof Badge>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Running: Story = {
  args: { glyph: "running", children: <Glyph word="running">Running</Glyph> },
  parameters: why("a live session must read as in motion without colour alone."),
};

export const Done: Story = {
  args: { glyph: "done", children: <Glyph word="done">Merged</Glyph> },
  parameters: why("a finished state swaps the ring for a solid mark and a check."),
};

export const Failed: Story = {
  args: { glyph: "failed", children: <Glyph word="failed">Refused: develop</Glyph> },
  parameters: why("a refusal must stand out from the neutral badges beside it."),
};

export const Attention: Story = {
  args: { glyph: "attention", children: <Glyph word="attention">Needs you</Glyph> },
  parameters: why("a state that waits on the operator carries the accent tint."),
};
