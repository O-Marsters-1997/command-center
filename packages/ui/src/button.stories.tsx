import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { expect } from "storybook/test";
import { why } from "../.storybook/why.ts";
import { Button } from "./button.tsx";

const meta = {
  title: "Button",
  component: Button,
  tags: ["autodocs"],
} satisfies Meta<typeof Button>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { children: "Default" },
  parameters: why("the default action when nothing needs emphasis."),
};

export const Primary: Story = {
  args: { variant: "primary", children: "Primary" },
  play: async ({ canvas }) => {
    const button = canvas.getByRole("button", { name: "Primary" });
    await expect(button).toHaveAttribute("data-variant", "primary");
    await expect(button).not.toHaveAttribute("data-small");
  },
  parameters: why("the one action a form exists to submit."),
};

export const Ghost: Story = {
  args: { variant: "ghost", children: "Ghost" },
  parameters: why("a secondary action that must not compete with the primary."),
};

export const Danger: Story = {
  args: { variant: "danger", children: "Kill" },
  parameters: why("a destructive action the operator must notice before pressing."),
};

export const Small: Story = {
  args: { small: true, children: "Small" },
  play: async ({ canvas }) => {
    const button = canvas.getByRole("button", { name: "Small" });
    await expect(button).toHaveAttribute("data-variant", "default");
    await expect(button).toHaveAttribute("data-small", "true");
  },
  parameters: why("a control in a dense row where the default size crowds its neighbours."),
};

export const Disabled: Story = {
  args: { disabled: true, children: "Disabled" },
  parameters: why("an action that is known and unavailable shows as inert, not hidden."),
};

export const Failed: Story = {
  args: { error: "The server failed (500). The cause is in its log.", children: "Kill" },
  parameters: why("a verb that failed shows its cause inline on the control."),
};
