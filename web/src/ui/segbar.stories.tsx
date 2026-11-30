import { Segbar } from "./segbar.tsx";

export default { title: "Segbar", component: Segbar };

export const Board = () => (
  <Segbar
    segments={[
      { word: "attention", count: 2, title: "Needs you" },
      { word: "running", count: 3 },
      { word: "ready", count: 4 },
      { word: "blocked", count: 5 },
      { word: "done", count: 8 },
    ]}
  />
);
