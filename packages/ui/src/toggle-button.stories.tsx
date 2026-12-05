import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { ToggleButton } from "./toggle-button.tsx";

const meta = {
  title: "ToggleButton",
  component: ToggleButton,
  tags: ["autodocs"],
} satisfies Meta<typeof ToggleButton>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Off: Story = {
  args: { children: "Whitespace", pressed: false },
  parameters: why("a view option the reader can hold on or off."),
};

export const Pressed: Story = {
  args: { children: "Whitespace", pressed: true },
  parameters: why("the held state shows through aria-pressed and a filled surface."),
};
