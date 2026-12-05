import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Bubble } from "./bubble.tsx";

const meta = {
  title: "Bubble",
  component: Bubble,
  tags: ["autodocs"],
  args: {
    meta: "You",
    children: "Queued follow-ups should survive a restart of cc. Can you persist them rather than keep them in memory?",
  },
} satisfies Meta<typeof Bubble>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  parameters: why("what the owner said to the agent, set apart from what the agent said back."),
};

export const Queued: Story = {
  args: { queued: true, meta: "Queued for when this run ends", children: "Also log how many follow-ups each drain sends." },
  parameters: why("a follow-up written while a run is going, outlined until the loop sends it."),
};
