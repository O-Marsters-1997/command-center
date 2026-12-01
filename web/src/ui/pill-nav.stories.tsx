import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { PillNav } from "./pill-nav.tsx";

const meta = {
  title: "PillNav",
  component: PillNav,
  tags: ["autodocs"],
} satisfies Meta<typeof PillNav>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Filters: Story = {
  args: {
    label: "ticket filters",
    links: [
      { href: "/tickets", label: "All", count: 9, current: true },
      { href: "/tickets?filter=ready", label: "Ready to launch", count: 4 },
      { href: "/tickets?filter=blocked", label: "Blocked", count: 0 },
      { href: "/tickets?filter=done", label: "Done" },
    ],
  },
  parameters: why("a list filter shows its counts and marks the current one."),
};
