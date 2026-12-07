import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { ListRow } from "./list-row.tsx";

const meta = {
  title: "ListRow",
  component: ListRow,
  tags: ["autodocs"],
} satisfies Meta<typeof ListRow>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    title: "Build the KPI strip",
    reference: "#1659",
    meta: ["feat/design-parity", "2 files", "opened 3h ago"],
    tail: "Waiting on review",
    trail: "4/4",
  },
  parameters: why("a list shows one item per line with its reference, facts and a trailing figure."),
};

export const Link: Story = {
  args: { ...Default.args, href: "#" },
  parameters: why("a row that opens its item highlights on hover."),
};
