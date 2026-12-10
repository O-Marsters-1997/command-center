import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Collapsible } from "./collapsible.tsx";

const meta = {
  title: "Collapsible",
  component: Collapsible,
  tags: ["autodocs"],
} satisfies Meta<typeof Collapsible>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Closed: Story = {
  args: { summary: "Tool output", children: <pre>exit status 0</pre> },
  parameters: why("detail the operator rarely needs stays out of the way until asked for."),
};

export const Open: Story = {
  args: { summary: "Prompt", open: true, children: <p>Implement issue 1551.</p> },
  parameters: why("the one section a page exists to show starts expanded."),
};

export const KeepMounted: Story = {
  args: { summary: "Done", keepMounted: true, children: <p>Rows stay in the layout at zero height.</p> },
  parameters: why("a rail group folds away yet its rows stay in the document, as the prototype's fold does."),
};
