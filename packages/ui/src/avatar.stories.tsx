import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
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
  parameters: why("a project is a name and an initial on a neutral mark."),
};

export const Titled: Story = {
  args: { initial: "D", title: "project d" },
  parameters: why("the full project name must be reachable when the initial is ambiguous."),
};
