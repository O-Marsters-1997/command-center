import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Flag } from "./flag.tsx";

const meta = {
  title: "Flag",
  component: Flag,
  tags: ["autodocs"],
} satisfies Meta<typeof Flag>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Plain: Story = {
  args: { children: "auto" },
  parameters: why("a neutral fact about a row, such as that it runs automatically."),
};

export const Warning: Story = {
  args: { warning: true, title: "rule main", children: "protected" },
  parameters: why("a constraint the operator could trip over, such as a protected branch."),
};
