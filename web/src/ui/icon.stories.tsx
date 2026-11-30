import { Icon } from "./icon.tsx";

export default { title: "Icon", component: Icon };

export const Names = () => (
  <div class="flex gap-2">
    <Icon name="chev" />
    <Icon name="x" />
  </div>
);
