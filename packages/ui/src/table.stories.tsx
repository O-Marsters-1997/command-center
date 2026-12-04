import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { why } from "../.storybook/why.ts";
import { Table } from "./table.tsx";

const meta = {
  title: "Table",
  component: Table,
  tags: ["autodocs"],
} satisfies Meta<typeof Table>;
export default meta;

type Story = StoryObj<typeof meta>;

const rows = (
  <>
    <thead>
      <tr>
        <th scope="col">Skill</th>
        <th scope="col" class="text-right">
          Tickets
        </th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td>tdd</td>
        <td class="text-right">12</td>
      </tr>
      <tr>
        <td>code-review</td>
        <td class="text-right">9</td>
      </tr>
    </tbody>
  </>
);

export const Default: Story = {
  args: { label: "skills", children: rows },
  parameters: why("tabular facts need real header cells and a name a screen reader can announce."),
};

export const Ledger: Story = {
  args: { label: "skills", ledger: true, children: rows },
  parameters: why("an insights ledger sets its column heads in mono caps to read as a record."),
};
