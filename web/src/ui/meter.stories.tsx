import { Meter } from "./meter.tsx";

export default { title: "Meter", component: Meter };

export const Running = () => <Meter word="running" percent={60} label="Context used" />;

export const Stale = () => <Meter word="attention" percent={85} label="Context used" stale />;
