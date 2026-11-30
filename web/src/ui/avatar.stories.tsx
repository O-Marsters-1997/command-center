import { Avatar } from "./avatar.tsx";

export default { title: "Avatar", component: Avatar };

export const Hues = () => (
  <div class="flex gap-2">
    <Avatar initial="A" />
    <Avatar initial="B" hue={1} />
    <Avatar initial="C" hue={2} />
    <Avatar initial="D" hue={3} title="project d" />
  </div>
);
