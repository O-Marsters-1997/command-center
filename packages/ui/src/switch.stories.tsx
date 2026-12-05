import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Switch } from "./switch.tsx";

const meta = {
  title: "Switch",
  component: Switch,
  tags: ["autodocs"],
} satisfies Meta<typeof Switch>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Off: Story = {
  args: { label: "Pause launches", checked: false },
  parameters: why("a setting that applies the moment it flips."),
};

export const On: Story = {
  args: { label: "Pause launches", checked: true },
  parameters: why("the on state must read apart from off without colour alone."),
};
