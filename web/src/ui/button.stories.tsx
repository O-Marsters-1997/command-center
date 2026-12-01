import { Button } from "./button.tsx";

export default { title: "Button", component: Button };

export const Variants = () => (
  <div class="flex flex-wrap gap-2">
    <Button>Default</Button>
    <Button variant="primary">Primary</Button>
    <Button variant="ghost">Ghost</Button>
    <Button variant="danger">Danger</Button>
    <Button small>Small</Button>
    <Button disabled>Disabled</Button>
  </div>
);

export const Failed = () => <Button error="The server failed (500). The cause is in its log.">Kill</Button>;
