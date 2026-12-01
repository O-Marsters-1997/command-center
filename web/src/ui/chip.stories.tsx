import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Chip } from "./chip.tsx";

const meta = {
  title: "Chip",
  component: Chip,
  tags: ["autodocs"],
} satisfies Meta<typeof Chip>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { children: "generated" },
  parameters: why("a plain label such as a repo name needs a pill that reads as a tag, not a button."),
};

export const Soft: Story = {
  args: { tone: "soft", children: "feature title" },
  parameters: why("an owner chip sits beside denser content and must recede."),
};

export const Compact: Story = {
  args: { size: "compact", children: "step 3" },
  parameters: why("a card step is monospaced and must not out-weigh the card title."),
};
