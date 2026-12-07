import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { LaunchBar } from "./launch-bar.tsx";

const feature = (name: string, now: number) => ({
  name,
  title: name,
  project: { name: "command-center" },
  path: `/f/${name}/launch`,
  now,
  on_unlock: 2,
  tickets: now + 2,
  waves: 2,
  meta: `${now + 2} tickets · ${now} ready now · 2 waves`,
});

const meta = {
  title: "LaunchBar",
  component: LaunchBar,
  tags: ["autodocs"],
  args: { onLaunch: () => undefined, onTrack: () => undefined },
  decorators: [(Story) => <div class="w-[420px]">{Story()}</div>],
} satisfies Meta<typeof LaunchBar>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Ready: Story = {
  args: {
    launcher: {
      project: "command-center",
      placeholder: "Launch a feature…",
      hint: "2 ready",
      note: "",
      track_repo: false,
      features: [feature("stream", 2), feature("settled", 1)],
    },
  },
  parameters: why("a project with work offers its ready features from one line, without leaving the page."),
};

export const NoProject: Story = {
  args: {
    launcher: {
      project: "",
      placeholder: "owner/repo, or a path to a local clone",
      hint: "",
      note: "Tracking a repo uses your GitHub login. Check it with gh auth status.",
      track_repo: true,
      features: [],
    },
  },
  parameters: why("with nothing tracked yet, the same line takes the repo to track."),
};
