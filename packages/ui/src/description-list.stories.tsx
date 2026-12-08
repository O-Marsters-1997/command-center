import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { DescriptionList } from "./description-list.tsx";

const meta = {
  title: "DescriptionList",
  component: DescriptionList,
  tags: ["autodocs"],
} satisfies Meta<typeof DescriptionList>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Stack: Story = {
  args: {
    children: (
      <>
        <dt>PR</dt>
        <dd>#1551</dd>
        <dt>Checks</dt>
        <dd>4/4 passing</dd>
      </>
    ),
  },
  parameters: why("a sidebar lists a few facts about one thing as label and value pairs."),
};

export const Rows: Story = {
  args: {
    layout: "rows",
    children: (
      <>
        <div>
          <dt>
            <kbd>g b</kbd>
          </dt>
          <dd>Go to the board</dd>
        </div>
        <div>
          <dt>
            <kbd>c</kbd>
          </dt>
          <dd>Launch a feature</dd>
        </div>
      </>
    ),
  },
  parameters: why("a key sheet lists what each key does with the key at the right edge."),
};
