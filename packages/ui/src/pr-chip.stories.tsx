import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { PRChip } from "./pr-chip.tsx";

const meta = {
  title: "PRChip",
  component: PRChip,
  tags: ["autodocs"],
} satisfies Meta<typeof PRChip>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { href: "https://github.com/acme/api/pull/212", label: "#212" },
  parameters: why("the pull request a run opened, one click from the card that reports it."),
};
