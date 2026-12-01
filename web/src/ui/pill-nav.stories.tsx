import { PillNav } from "./pill-nav.tsx";

export default { title: "PillNav", component: PillNav };

export const Filters = () => (
  <PillNav
    label="ticket filters"
    links={[
      { href: "/tickets", label: "All", count: 9, current: true },
      { href: "/tickets?filter=ready", label: "Ready to launch", count: 4 },
      { href: "/tickets?filter=blocked", label: "Blocked", count: 0 },
      { href: "/tickets?filter=done", label: "Done" },
    ]}
  />
);
