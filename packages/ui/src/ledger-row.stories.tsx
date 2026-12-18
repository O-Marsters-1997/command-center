import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { LedgerRow } from "./ledger-row.tsx";

const meta = {
  title: "LedgerRow",
  component: LedgerRow,
  tags: ["autodocs"],
  args: {
    age: "1h",
    row: {
      ref: "#205",
      path: "/s/acme/web/205",
      title: "Result card per run",
      glyph: "done",
      outcome: "Merged",
      facts: "3h 20m launch to merge · 1 push to green · 2 runs",
      feature_title: "talk",
      repo: "acme/web",
      spend: { pct: "~4.2%", usd: "$2.10", estimated: true, calibrating: false },
      age: { stamp: "2026-12-07T13:00:00Z" },
    },
  },
} satisfies Meta<typeof LedgerRow>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Merged: Story = {
  parameters: why("a settled ticket is a record: what it settled with, where it lived and what it cost."),
};

export const ClosedNotMerged: Story = {
  args: {
    row: {
      ref: "#39",
      path: "/s/acme/web/39",
      title: "Fake clock for the scheduler",
      glyph: "done",
      outcome: "Closed, not merged",
      facts: "PR closed without merging · worktree freed",
      feature_title: "testing",
      repo: "olly/job-scraper",
      spend: { pct: "1.4%", usd: "$0.70", estimated: false, calibrating: false },
      age: { stamp: "2026-12-05T13:00:00Z" },
    },
    age: "2d",
  },
  parameters: why("closing without a merge is a settled outcome too, and the row says so in words."),
};
