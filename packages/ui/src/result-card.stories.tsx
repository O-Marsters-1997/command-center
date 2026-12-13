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
    label: "Run 1",
    glyph: "done",
    word: "Done",
    meta: "42m · 21 tool calls · $2.61",
    children:
      "Opened PR #212. The loop now drains queued follow-ups when a run ends, and the composer shows “Queued for when this run ends” while one is going.",
    foot: <PRChip href="https://github.com/acme/api/pull/212" label="#212" />,
  },
} satisfies Meta<typeof ResultCard>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  parameters: why("a finished run reduced to what it did, so the latest run leads the transcript."),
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
  parameters: why("a finished run whose transcript can be reopened in place without leaving the card."),
};

export const LogExpired: Story = {
  args: { run: <p class="m-0">kept</p>, runNoun: "transcript", expired: true, foot: undefined },
  parameters: why("a settled run whose log was pruned says so instead of offering a transcript that is gone."),
};

export const Failed: Story = {
  args: { glyph: "failed", word: "Failed", foot: undefined, children: "CI failed on go test after the push." },
  parameters: why("a run that ended badly, so the outcome reads before the message."),
};

export const WithDiffstat: Story = {
  args: { diffstat: { added: 142, deleted: 31 } },
  parameters: why("a finished run that changed code shows how much, before the PR link."),
};
