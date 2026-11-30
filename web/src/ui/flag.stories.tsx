import { Flag } from "./flag.tsx";

export default { title: "Flag", component: Flag };

export const Plain = () => <Flag>auto</Flag>;

export const Warning = () => (
  <Flag warning title="rule main">
    protected
  </Flag>
);
