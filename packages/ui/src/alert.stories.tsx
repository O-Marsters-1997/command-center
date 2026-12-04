import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Alert } from "./alert.tsx";

const meta = {
  title: "Alert",
  component: Alert,
  tags: ["autodocs"],
} satisfies Meta<typeof Alert>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Failed: Story = {
  args: { word: "failed", children: "The last tick could not read the repo." },
  parameters: why("a failure the operator must see before trusting the page."),
};

export const Note: Story = {
  args: { word: "ready", note: true, children: "Using default settings." },
  parameters: why("information that needs no action reads quieter than a failure."),
};

export const Reconnecting: Story = {
  args: { word: "attention", children: "Reconnecting. Last update 4s." },
  parameters: why("the stream dropped and the page is showing stale data."),
};

export const DatabaseUnreachable: Story = {
  args: { word: "failed", children: "Database unreachable." },
  parameters: why("the server is up but its database is not, so no view can refresh."),
};
