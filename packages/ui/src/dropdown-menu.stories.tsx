import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { DropdownMenu } from "./dropdown-menu.tsx";

const meta = {
  title: "DropdownMenu",
  component: DropdownMenu,
  tags: ["autodocs"],
} satisfies Meta<typeof DropdownMenu>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Actions: Story = {
  args: {
    label: "Actions",
    items: [
      { label: "Retry", onSelect: () => {} },
      { label: "Kill", onSelect: () => {} },
    ],
  },
  parameters: why("a row's secondary verbs live behind one popover instead of a button each."),
};

export const Switcher: Story = {
  args: {
    label: "health",
    chevron: true,
    items: [
      { label: "health", hint: "1 of 2 merged", onSelect: () => {} },
      { label: "billing", hint: "0 of 3 merged", onSelect: () => {} },
    ],
  },
  parameters: why("a page title that switches to a sibling: the chevron sits inside the trigger so it opens the menu."),
};

export const Sections: Story = {
  args: {
    label: "Session actions",
    title: "Session",
    icon: "more",
    items: [
      { label: "Re-run", group: "run", key: "R", onSelect: () => {} },
      { label: "Kill", group: "run", disabled: true, hint: "No live agent run", onSelect: () => {} },
      { label: "Raise PR", group: "pr", disabled: true, hint: "PR #212 exists", onSelect: () => {} },
      { label: "Remove worktree", group: "danger", onSelect: () => {} },
    ],
  },
  parameters: why("the session's verbs menu: grouped sections, unavailable verbs disabled with their reason."),
};
