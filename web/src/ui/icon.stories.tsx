import { Icon } from "./icon.tsx";

export default { title: "Icon", component: Icon };

export const All = () => (
  <div class="flex gap-3">
    <Icon name="chev" />
    <Icon name="x" />
    <Icon name="broom" />
    <Icon name="search" />
    <Icon name="panel" />
    <Icon name="term" />
  </div>
);
