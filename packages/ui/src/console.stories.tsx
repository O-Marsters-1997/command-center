import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Console } from "./console.tsx";

const meta = {
  title: "Console",
  component: Console,
  tags: ["autodocs"],
  args: { onLaunch: () => undefined, onTrack: () => undefined },
} satisfies Meta<typeof Console>;
export default meta;

type Story = StoryObj<typeof meta>;

export const FirstRunNoProject: Story = {
  args: {
    state: {
      kind: "first-run",
      title: "Add a project",
      body: "Command Centre runs coding agents on your GitHub tickets, one worktree per ticket. Start by tracking a repo.",
      actions: [{ label: "Add a project", path: "/repos", key: "⏎", primary: true }],
      keys: [
        { label: "Go to Projects", keys: ["G", "P"] },
        { label: "Show shortcuts", keys: ["?"] },
      ],
      compact: false,
      chips: [],
      clear: "",
      launcher: {
        project: "",
        placeholder: "owner/repo, or a path to a local clone",
        hint: "",
        note: "Tracking a repo uses your GitHub login. Check it with gh auth status.",
        track_repo: true,
        features: [],
      },
    },
  },
  parameters: why("a fresh install says what to do first instead of showing empty lists."),
};

export const FirstRunLaunch: Story = {
  args: {
    state: {
      kind: "first-run",
      title: "Launch your first feature",
      body: "Launch a feature and its tickets become a graph: agents start on the ones with no blockers, and the rest wait for theirs to merge.",
      actions: [{ label: "Launch a feature", path: "/launch", key: "C", primary: true }],
      keys: [
        { label: "Show ready features", keys: ["C"] },
        { label: "Search", keys: ["⌘", "K"] },
      ],
      compact: false,
      chips: [],
      clear: "",
      launcher: {
        project: "command-center",
        placeholder: "Launch a feature…",
        hint: "2 ready",
        note: "",
        track_repo: false,
        features: [
          {
            name: "stream",
            title: "stream",
            project: { name: "command-center" },
            path: "/f/stream/launch",
            now: 2,
            on_unlock: 3,
            tickets: 5,
            waves: 2,
            meta: "5 tickets · 2 ready now · 2 waves",
          },
        ],
      },
    },
  },
  parameters: why("a tracked project with no tickets offers the one next step."),
};

export const CaughtUp: Story = {
  args: {
    state: {
      kind: "caught-up",
      title: "No open tickets",
      body: "All 12 tickets launched in this project have settled.",
      actions: [{ label: "Show done", path: "/tickets?filter=done", key: "", primary: false }],
      keys: [],
      compact: false,
      chips: [],
      clear: "",
      launcher: null,
    },
  },
  parameters: why("a list that is empty because the work is finished reads as done, not broken."),
};

export const CaughtUpCompact: Story = {
  args: {
    state: {
      kind: "caught-up",
      title: "All caught up",
      body: "Nothing needs you, and no agent is running or queued. 3 tickets settled since Fri 17:40; the last 2h ago.",
      actions: [{ label: "Launch a feature", path: "/launch", key: "C", primary: true }],
      keys: [
        { label: "Show ready features", keys: ["C"] },
        { label: "Search", keys: ["⌘", "K"] },
      ],
      compact: true,
      chips: [],
      clear: "",
      launcher: null,
    },
  },
  parameters: why("when a ledger follows, the console stays short and its shortcuts share one line."),
};

export const Filtered: Story = {
  args: {
    state: {
      kind: "filtered",
      title: "No open tickets match",
      body: "Nothing open matches all 2 filters. Remove one, or clear them.",
      actions: [{ label: "Clear filters", path: "/tickets", key: "Esc", primary: false }],
      keys: [],
      compact: false,
      chips: [
        { label: "Feature: stream", path: "/tickets?filter=done" },
        { label: "State: Done", path: "/tickets?feature=stream" },
      ],
      clear: "/tickets",
      launcher: null,
    },
  },
  parameters: why("filters that match nothing name each filter and how to remove it."),
};
