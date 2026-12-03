import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { TrayPanel } from "./tray-panel.tsx";

const age = () => "4m";
const onUndo = async () => {};

const meta = {
  title: "TrayPanel",
  component: TrayPanel,
  tags: ["autodocs"],
} satisfies Meta<typeof TrayPanel>;
export default meta;

type Story = StoryObj<typeof meta>;

const since = { stamp: new Date(Date.now() - 4 * 60_000).toISOString() };

export const Busy: Story = {
  args: {
    age,
    onUndo,
    tray: {
      glyph: "running",
      in_progress: [
        {
          id: 1,
          ticket: "https://github.com/acme/web/issues/4",
          verb: "launch",
          action: "launch",
          ref: "#4",
          phase: "queued",
          glyph: "pending",
          since,
          undo_until: new Date(Date.now() + 30_000).toISOString(),
          auto: false,
          path: "/s/acme/web/4",
        },
      ],
      recent: [{ at: new Date().toISOString(), action: "merge", ref: "#3", phase: "done" }],
    },
  },
  parameters: why("queued and recent intents show what the loop is about to do or just did."),
};

export const Idle: Story = {
  args: { age, onUndo, tray: { glyph: "done", in_progress: [], recent: [] } },
  parameters: why("an empty tray says nothing is pending rather than showing a blank panel."),
};
