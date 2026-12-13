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

export const PanelBar: Story = {
  args: {
    label: "Details view",
    variant: "panel",
    tabs: [
      { id: "diff", label: "Changes", icon: "changes", count: 6, panel: <p>Changed files.</p> },
      { id: "checks", label: "Checks", icon: "checks", panel: <p>CI on the pull request.</p> },
      { id: "overview", label: "Details", icon: "details", panel: <p>The session at a glance.</p> },
    ],
  },
  parameters: why("a side panel's views are icons in a bar under the panel edge, so the panel stays narrow."),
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

export const LinksWithIcons: Story = {
  args: { label: "factory views", tabs: [] },
  render: () => (
    <TabLinks
      label="factory views"
      links={[
        { href: "/factory?tab=queue", label: "Queue", icon: "launch", current: true },
        { href: "/factory?tab=pipeline", label: "Pipeline", icon: "board" },
      ]}
    />
  ),
  parameters: why("a page's views carry an icon each so the two read apart at a glance."),
};
