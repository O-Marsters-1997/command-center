import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Banner } from "./banner.tsx";

const meta = {
  title: "Banner",
  component: Banner,
  tags: ["autodocs"],
} satisfies Meta<typeof Banner>;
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
