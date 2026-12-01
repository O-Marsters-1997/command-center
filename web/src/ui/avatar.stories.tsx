import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Avatar } from "./avatar.tsx";

const meta = {
  title: "Avatar",
  component: Avatar,
  tags: ["autodocs"],
} satisfies Meta<typeof Avatar>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { initial: "A" },
  parameters: why("a project with no chosen hue still needs a mark."),
};

export const Hued: Story = {
  args: { initial: "B", hue: 2 },
  parameters: why("the hue is how an operator tells projects apart at a glance."),
};

export const Titled: Story = {
  args: { initial: "D", hue: 3, title: "project d" },
  parameters: why("the full project name must be reachable when the initial is ambiguous."),
};
