import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Button } from "./button.tsx";
import { NeedsCard } from "./needs-card.tsx";

const meta = {
  title: "NeedsCard",
  component: NeedsCard,
  tags: ["autodocs"],
  args: {
    glyph: "attention",
    word: "Needs you",
    title: "Combine queued follow-ups, or send them in order?",
    why: "Two follow-ups can be queued during one run. Combining them saves a run; sending them in order keeps each answer separate.",
    children: (
      <>
        <Button variant="primary">Reply</Button>
        <Button>Combine into one prompt</Button>
        <Button>Send in order</Button>
      </>
    ),
  },
} satisfies Meta<typeof NeedsCard>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Attention: Story = {
  parameters: why("the agent asked a question only the owner can answer, docked above the composer."),
};

export const Failed: Story = {
  args: {
    tone: "failed",
    glyph: "failed",
    word: "Failed",
    title: "CI failed on go test",
    why: "TestDrainAfterRestart: want 2 prompts after restart, got 1.",
    children: (
      <>
        <Button variant="primary">Fix CI</Button>
        <Button>Re-run</Button>
      </>
    ),
  },
  parameters: why("a run that failed, with the verbs that recover it."),
};

export const Quiet: Story = {
  args: {
    tone: "quiet",
    glyph: "done",
    word: "Merged",
    title: "PR #212 merged into main",
    why: "Nothing is left to push. Settle closes the issue and removes the worktree.",
    children: <Button variant="primary">Settle</Button>,
  },
  parameters: why("a session that is finished and only needs tidying, so the card stays calm."),
};
