import { Ribbon } from "./ribbon.tsx";

export default { title: "Ribbon", component: Ribbon };

export const Attention = () => <Ribbon word="attention">Review me</Ribbon>;

export const Failed = () => <Ribbon word="failed">A human must repair this</Ribbon>;
