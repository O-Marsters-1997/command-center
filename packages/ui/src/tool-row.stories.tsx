import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { ToolRow } from "./tool-row.tsx";

const meta = {
  title: "ToolRow",
  component: ToolRow,
  tags: ["autodocs"],
} satisfies Meta<typeof ToolRow>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { verb: "Edit", target: "apps/server/internal/loop/drain.go", meta: "+14 −3" },
  parameters: why("one tool call in a transcript, quiet enough that the agent's prose leads."),
};

export const LongVerb: Story = {
  args: { verb: "state_entered", target: "ready: no blockers" },
  parameters: why("a record verb longer than the verb column, which stays on one line instead of breaking mid-word."),
};

export const Failed: Story = {
  args: { verb: "Ran", target: "gh run watch 1189042", failed: true },
  parameters: why("a call that failed, marked so it is found without opening its output."),
};
