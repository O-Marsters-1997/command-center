import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { PRChip } from "./pr-chip.tsx";
import { ResultCard } from "./result-card.tsx";
import { ToolRow } from "./tool-row.tsx";

const meta = {
  title: "ResultCard",
  component: ResultCard,
  tags: ["autodocs"],
  args: {
    worked: "Worked for 42m",
    label: "Run 1",
    children:
      "Opened PR #212. The loop now drains queued follow-ups when a run ends, and the composer shows “Queued for when this run ends” while one is going.",
    foot: (
      <>
        <span>21 tool calls</span>
        <span>$2.61</span>
        <span class="ml-auto">
          <PRChip href="https://github.com/acme/api/pull/212" label="#212" />
        </span>
      </>
    ),
  },
} satisfies Meta<typeof ResultCard>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  parameters: why("a finished run reduced to what it said last, so the transcript reads as a conversation."),
};

export const WithRun: Story = {
  args: {
    run: (
      <>
        <p class="m-0 text-read leading-read">I’ll start with how a follow-up becomes a prompt today.</p>
        <ToolRow verb="Read" target="apps/server/internal/loop/tick.go" />
      </>
    ),
  },
  parameters: why("a finished run whose work can be unfolded in place from its Worked-for line."),
};

export const WithDiffstat: Story = {
  args: { diffstat: { added: 142, deleted: 31 } },
  parameters: why("a finished run that changed code shows how much, before the PR link."),
};

export const LogExpired: Story = {
  args: { run: <p class="m-0">kept</p>, expired: true, foot: undefined },
  parameters: why("a settled run whose log was pruned says so instead of offering a transcript that is gone."),
};
