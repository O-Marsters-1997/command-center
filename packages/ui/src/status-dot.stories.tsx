import { For } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { StatusDot } from "./status-dot.tsx";

const meta = {
  title: "StatusDot",
  component: StatusDot,
  tags: ["autodocs"],
} satisfies Meta<typeof StatusDot>;
export default meta;

type Story = StoryObj<typeof meta>;

const words = ["blocked", "ready", "running", "pending", "checking", "attention", "done", "failed"];

export const AllWords: Story = {
  args: { word: "ready" },
  parameters: why("every state word `view` can send must have a distinct glyph."),
  render: () => (
    <div class="flex flex-wrap gap-4">
      <For each={words}>{(word) => <StatusDot word={word}>{word}</StatusDot>}</For>
    </div>
  ),
};

export const Titled: Story = {
  args: { word: "ready", title: "Ready to launch" },
  parameters: why("a glyph alone needs a title so its meaning is reachable."),
};

export const Knobs: Story = {
  args: { word: "attention", children: "attention" },
  parameters: why("a parent resizes and recolours a glyph through custom properties, never by reaching in."),
  render: () => (
    <div class="flex gap-4 [--glyph-size:18px] [--glyph-weight:600] [--glyph-fg:var(--color-accent-ink)]">
      <StatusDot word="attention">attention</StatusDot>
      <StatusDot word="done">done</StatusDot>
    </div>
  ),
};

export const Pulsing: Story = {
  args: { word: "running", pulse: true, title: "Running", children: "running" },
  parameters: why("live work pulses so a stalled row reads as different from a running one."),
};
