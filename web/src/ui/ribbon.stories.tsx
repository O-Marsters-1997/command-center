import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Ribbon } from "./ribbon.tsx";

const meta = {
  title: "Ribbon",
  component: Ribbon,
  tags: ["autodocs"],
} satisfies Meta<typeof Ribbon>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Attention: Story = {
  args: { word: "attention", children: "Review me" },
  parameters: why("work that waits on the operator."),
};

export const Failed: Story = {
  args: { word: "failed", children: "A human must repair this" },
  parameters: why("work that stopped and only a human can repair."),
};
