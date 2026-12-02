import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { ConnectionBanner } from "./connection-banner.tsx";

const meta = {
  title: "ConnectionBanner",
  component: ConnectionBanner,
  tags: ["autodocs"],
} satisfies Meta<typeof ConnectionBanner>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Reconnecting: Story = {
  args: { notice: { word: "attention", text: "Reconnecting. Last update 4s." } },
  parameters: why("the stream dropped and the page is showing stale data."),
};

export const DatabaseUnreachable: Story = {
  args: { notice: { word: "failed", text: "Database unreachable." } },
  parameters: why("the server is up but its database is not, so no view can refresh."),
};

export const Offline: Story = {
  args: { notice: { word: "failed", text: "Offline. Showing the last view." } },
  parameters: why("the browser is offline, so the last view is all there is."),
};
