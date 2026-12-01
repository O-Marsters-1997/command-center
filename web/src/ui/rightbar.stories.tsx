import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { stackProps } from "../page-styles.ts";
import { Rightbar } from "./rightbar.tsx";

const meta = {
  title: "Rightbar",
  component: Rightbar,
  tags: ["autodocs"],
} satisfies Meta<typeof Rightbar>;
export default meta;

type Story = StoryObj<typeof meta>;

export const DetailsAndActivity: Story = {
  args: {
    inProgress: 2,
    details: (
      <dl class={stackProps}>
        <dt>Tickets</dt>
        <dd>4</dd>
      </dl>
    ),
    activity: <p class="m-0 text-muted">Nothing in progress</p>,
  },
  parameters: why("the rail beside a page carries its details and what is in progress."),
};
