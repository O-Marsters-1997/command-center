import { createSignal } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Button } from "./button.tsx";
import { Overlay } from "./overlay.tsx";

const meta = {
  title: "Overlay",
  component: Overlay,
  tags: ["autodocs"],
} satisfies Meta<typeof Overlay>;
export default meta;

type Story = StoryObj<typeof meta>;

export const FullViewport: Story = {
  args: { open: false, title: "Settings", onClose: () => {} },
  parameters: why("a surface that takes the whole viewport still leaves the page beneath it mounted."),
  render: () => {
    const [open, setOpen] = createSignal(false, { name: "overlay-open" });
    return (
      <>
        <Button onClick={() => setOpen(true)}>Open overlay</Button>
        <Overlay open={open()} title="Settings" onClose={() => setOpen(false)}>
          <Button onClick={() => setOpen(false)}>Close</Button>
        </Overlay>
      </>
    );
  },
};
