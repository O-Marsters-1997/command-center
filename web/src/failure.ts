export function failureText(event: "responseError" | "sendError", status?: number): string {
  if (event === "sendError") return "Could not reach the server.";
  if (status === 503) return "The database is unreachable.";
  return `The server failed (${status ?? "no status"}). The cause is in its log.`;
}

export function verbFailure(status: number, body: string): string {
  return status === 409 && body.trim() ? body.trim() : failureText("responseError", status);
}

export type ConnectionState = {
  online: boolean;
  streamDown: boolean;
  databaseDown: boolean;
};

export type ConnectionNotice = { word: "failed" | "attention"; text: string };

export function connectionNotice(
  state: ConnectionState,
  lastUpdate: string,
  databaseText: string,
): ConnectionNotice | undefined {
  if (!state.online) return { word: "failed", text: "Offline. Showing the last view." };
  if (state.databaseDown) return { word: "failed", text: databaseText };
  if (state.streamDown) return { word: "attention", text: `Reconnecting. Last update ${lastUpdate}.` };
  return undefined;
}
