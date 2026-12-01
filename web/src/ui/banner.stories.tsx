import { Banner } from "./banner.tsx";

export default { title: "Banner", component: Banner };

export const Failed = () => <Banner word="failed">The last tick could not read the repo.</Banner>;

export const Note = () => (
  <Banner word="ready" note>
    Using default settings.
  </Banner>
);
