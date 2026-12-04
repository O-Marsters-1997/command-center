import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { PageHeader } from "./page-header.tsx";

const meta = {
  title: "PageHeader",
  component: PageHeader,
  tags: ["autodocs"],
} satisfies Meta<typeof PageHeader>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Purpose: Story = {
  args: { children: "What was asked of command centre and how it ended, over the last 30 days." },
  parameters: why("a page opens with one line saying what it is for."),
};

export const WithBackLink: Story = {
  args: { back: "/", children: "9 open across 3 features in 2 projects." },
  parameters: why("on a narrow screen the rail is hidden, so the page links back to the sections list."),
};
