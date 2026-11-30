import { Menu } from "./menu.tsx";

export default { title: "Menu", component: Menu };

export const Actions = () => (
  <Menu
    label="Actions"
    items={[
      { label: "Retry", onSelect: () => {} },
      { label: "Kill", onSelect: () => {} },
    ]}
  />
);
