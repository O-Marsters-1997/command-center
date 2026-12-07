import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Field } from "./field.tsx";
import { Input } from "./input.tsx";

const meta = {
  title: "Field",
  component: Field,
  tags: ["autodocs"],
} satisfies Meta<typeof Field>;
export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { label: "Project name", for: "project-name", children: <Input id="project-name" /> },
  parameters: why("a control needs a visible label tied to it."),
};

export const WithHelp: Story = {
  args: {
    label: "Branch",
    for: "branch",
    help: "The base the ticket branches from.",
    children: <Input id="branch" value="main" />,
  },
  parameters: why("a setting whose effect is not obvious explains itself beneath the control."),
};
