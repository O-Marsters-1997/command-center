import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Kbd } from "./kbd.tsx";

const meta = {
  title: "Kbd",
  component: Kbd,
  tags: ["autodocs"],
} satisfies Meta<typeof Kbd>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { children: "?" },
  parameters: why("a shortcut the operator can press instead of clicking."),
};

export const Chord: Story = {
  args: { children: "⌘↵" },
  parameters: why("a modifier chord that sits on one keycap."),
};
