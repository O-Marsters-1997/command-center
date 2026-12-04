import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { button } from "./button.tsx";
import { Popover } from "./popover.tsx";

const meta = {
  title: "Popover",
  component: Popover,
  tags: ["autodocs"],
} satisfies Meta<typeof Popover>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Activity: Story = {
  args: {
    trigger: "Activity",
    label: "Activity, 1 in progress",
    triggerClass: button({ variant: "ghost", small: true }),
    children: <p class="m-0">Nothing in progress</p>,
  },
  parameters: why("a glanceable summary lives behind a button, away from the page it floats over."),
};
