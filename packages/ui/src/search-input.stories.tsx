import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { SearchInput } from "./search-input.tsx";

const meta = {
  title: "SearchInput",
  component: SearchInput,
  tags: ["autodocs"],
} satisfies Meta<typeof SearchInput>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { "aria-label": "Search activity", placeholder: "Search ref, title, feature" },
  parameters: why("a list the operator narrows by typing."),
};

export const WithShortcut: Story = {
  args: { "aria-label": "Search sessions", placeholder: "Search or jump to…", shortcut: "⌘K" },
  parameters: why("a search the operator reaches from anywhere, so the key is shown in the field."),
};
