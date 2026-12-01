import { createSignal } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Button } from "./button.tsx";
import { Dialog } from "./dialog.tsx";

const meta = {
  title: "Dialog",
  component: Dialog,
  tags: ["autodocs"],
} satisfies Meta<typeof Dialog>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Modal: Story = {
  args: { open: false, title: "Kill session", onClose: () => {} },
  parameters: why("a destructive verb asks for confirmation in a modal before it runs."),
  render: () => {
    const [open, setOpen] = createSignal(false, { name: "dialog-open" });
    return (
      <>
        <Button onClick={() => setOpen(true)}>Open dialog</Button>
        <Dialog open={open()} title="Kill session" onClose={() => setOpen(false)}>
          <p>This stops the agent and keeps the worktree.</p>
          <Button variant="danger" onClick={() => setOpen(false)}>
            Kill
          </Button>
        </Dialog>
      </>
    );
  },
};
