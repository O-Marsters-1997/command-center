import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Tabs } from "./tabs.tsx";

const meta = {
  title: "Tabs",
  component: Tabs,
  tags: ["autodocs"],
} satisfies Meta<typeof Tabs>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Request: Story = {
  args: {
    label: "Request view",
    tabs: [
      { id: "prompt", label: "Prompt", panel: <p>The prompt sent to the agent.</p> },
      { id: "comments", label: "Comments", panel: <p>Pending review comments.</p> },
      { id: "files", label: "Files", panel: <p>Changed files.</p> },
    ],
  },
  parameters: why("one request split into views the operator switches between by keyboard or pointer."),
};
