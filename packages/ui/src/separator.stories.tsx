import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Button } from "./button.tsx";
import { Separator } from "./separator.tsx";

const meta = {
  title: "Separator",
  component: Separator,
  tags: ["autodocs"],
} satisfies Meta<typeof Separator>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: () => (
    <div class="flex items-center">
      <Button>Launch</Button>
      <Separator />
      <Button variant="ghost">Cancel</Button>
    </div>
  ),
  parameters: why("a toolbar groups related controls without a heavier border."),
};
