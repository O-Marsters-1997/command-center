import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { SettledSummary } from "./settled-summary.tsx";

const meta = {
  title: "SettledSummary",
  component: SettledSummary,
  tags: ["autodocs"],
  args: {
    age: "3d",
    summary: {
      outcome: "Merged",
      pr: "#212",
      pr_path: "https://github.com/acme/api/pull/212",
      launch_to_merge: "3h 20m",
      pushes_to_green: "1",
      cost: "$2.10",
      settled: { stamp: "2026-12-04T13:00:00Z" },
    },
  },
} satisfies Meta<typeof SettledSummary>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Merged: Story = {
  parameters: why("a settled ticket's page opens on how it ended, before any run."),
};

export const ClosedNotMerged: Story = {
  args: {
    summary: {
      outcome: "Closed, not merged",
      pr: "",
      pr_path: "",
      launch_to_merge: "—",
      pushes_to_green: "—",
      cost: "$0.40",
      settled: { stamp: "2026-12-04T13:00:00Z" },
    },
  },
  parameters: why("a ticket that never merged shows dashes, not zeros, and no PR link."),
};
