import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Toast } from "./toast.tsx";

const meta = {
  title: "Toast",
  component: Toast,
  tags: ["autodocs"],
} satisfies Meta<typeof Toast>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Message: Story = {
  args: { children: "Copied the branch name" },
  parameters: why("a quiet confirmation that needs no reply."),
};

export const WithUndo: Story = {
  args: { children: "Comment deleted", action: "Undo", onAction: () => {} },
  parameters: why("a reversible delete offers its undo while the message is on screen."),
};
