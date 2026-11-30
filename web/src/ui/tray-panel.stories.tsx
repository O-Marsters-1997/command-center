import { TrayPanel } from "./tray-panel.tsx";

export default { title: "TrayPanel", component: TrayPanel };

const since = { stamp: new Date(Date.now() - 4 * 60_000).toISOString() };

export const Busy = () => (
  <TrayPanel
    tray={{
      glyph: "running",
      in_progress: [
        {
          id: 1,
          ticket: "https://github.com/acme/web/issues/4",
          verb: "launch",
          action: "launch",
          ref: "#4",
          phase: "queued",
          glyph: "pending",
          since,
          undo_until: new Date(Date.now() + 30_000).toISOString(),
          auto: false,
          path: "/s/acme/web/4",
        },
      ],
      recent: [{ at: new Date().toISOString(), action: "merge", ref: "#3", phase: "done" }],
    }}
  />
);

export const Idle = () => <TrayPanel tray={{ glyph: "done", in_progress: [], recent: [] }} />;
