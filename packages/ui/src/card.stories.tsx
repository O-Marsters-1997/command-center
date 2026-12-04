import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Card } from "./card.tsx";

const meta = {
  title: "Card",
  component: Card,
  tags: ["autodocs"],
} satisfies Meta<typeof Card>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Plain: Story = {
  args: { children: "A block with no state." },
  parameters: why("grouped content that carries no state needs no edge."),
};

export const Attention: Story = {
  args: { word: "attention", children: "Review me" },
  parameters: why("work that waits on the operator."),
};

export const Failed: Story = {
  args: { word: "failed", children: "A human must repair this" },
  parameters: why("work that stopped and only a human can repair."),
};
