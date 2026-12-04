import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { TabLinks, Tabs } from "./tabs.tsx";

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

export const Links: Story = {
  args: { label: "ticket filters", tabs: [] },
  render: () => (
    <TabLinks
      label="ticket filters"
      links={[
        { href: "/tickets", label: "All", count: 9, current: true },
        { href: "/tickets?filter=ready", label: "Ready to launch", count: 4 },
        { href: "/tickets?filter=blocked", label: "Blocked", count: 0 },
        { href: "/tickets?filter=done", label: "Done" },
      ]}
    />
  ),
  parameters: why("a list filter shows its counts and marks the current one."),
};
