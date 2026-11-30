import { ConnectionBanner } from "./connection-banner.tsx";

export default { title: "ConnectionBanner", component: ConnectionBanner };

export const Reconnecting = () => (
  <ConnectionBanner notice={{ word: "attention", text: "Reconnecting. Last update 4s." }} />
);

export const DatabaseUnreachable = () => (
  <ConnectionBanner notice={{ word: "failed", text: "Database unreachable." }} />
);

export const Offline = () => (
  <ConnectionBanner notice={{ word: "failed", text: "Offline. Showing the last view." }} />
);
