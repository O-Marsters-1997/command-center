import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { button } from "./button.tsx";
import { PageBar } from "./page-header.tsx";
import { TabLinks } from "./tabs.tsx";

const meta = {
  title: "PageBar",
  component: PageBar,
  tags: ["autodocs"],
} satisfies Meta<typeof PageBar>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Plain: Story = {
  args: { title: "Activity", sub: "What was asked of command centre and how it ended, over the last 30 days." },
  parameters: why("a page opens with its name and one line saying what it is for."),
};

export const WithActions: Story = {
  args: {
    title: "All tickets",
    sub: "9 open across 3 features in 2 projects.",
    actions: (
      <a class={button()} href="/launch">
        Launch a feature
      </a>
    ),
  },
  parameters: why("the page's main action sits on the right of the bar."),
};

export const WithCrumbAndTabs: Story = {
  args: {
    title: "checkout",
    crumb: "billing ›",
    sub: "launched 2h ago · 6 tickets in 3 waves",
    tabs: (
      <TabLinks
        label="Feature views"
        links={[
          { href: "/graph", label: "Graph" },
          { href: "/", label: "Board", current: true },
          { href: "/waves", label: "Waves" },
        ]}
      />
    ),
  },
  parameters: why("a page with views shows them as underline tabs on a hairline under the bar."),
};
