import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../../.storybook/why.ts";
import { Swatches } from "./swatches.tsx";

const meta = {
  title: "Swatches",
  component: Swatches,
  tags: ["autodocs"],
} satisfies Meta<typeof Swatches>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Chosen: Story = {
  args: { hues: [1, 2, 3], checked: 2 },
  parameters: why("choosing a project hue shows the current choice."),
};
