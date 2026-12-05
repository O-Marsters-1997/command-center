import { createSignal } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { AlertDialog } from "./alert-dialog.tsx";
import { Button } from "./button.tsx";

const meta = {
  title: "AlertDialog",
  component: AlertDialog,
  tags: ["autodocs"],
} satisfies Meta<typeof AlertDialog>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Destructive: Story = {
  args: {
    open: false,
    title: "Kill session",
    body: "This stops the agent and keeps the worktree.",
    risk: [
      ["Ticket", "#1585"],
      ["Spend so far", "$4.20"],
    ],
    action: "Kill",
    onConfirm: () => {},
    onCancel: () => {},
  },
  parameters: why("a verb that cannot be undone names what it costs before it runs."),
  render: (args) => {
    const [open, setOpen] = createSignal(false, { name: "alert-dialog-open" });
    return (
      <>
        <Button onClick={() => setOpen(true)}>Open alert</Button>
        <AlertDialog {...args} open={open()} onConfirm={() => setOpen(false)} onCancel={() => setOpen(false)} />
      </>
    );
  },
};
