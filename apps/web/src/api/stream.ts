import { createRoot, createSignal } from "solid-js";
import { streamAlive, streamLost } from "../primitives/connection.ts";

export type StreamEvent = "event" | "up" | "down";
export type StreamSource = (onEvent: (event: StreamEvent) => void) => () => void;

const [streamSeq, setStreamSeq] = createRoot(() => createSignal(0));
export { streamSeq };

const [settledStreamSeq, setSettledStreamSeq] = createRoot(() => createSignal(0, { name: "stream-settled-seq" }));
export { settledStreamSeq };

const SETTLE_MS = 400;
let settleTimer: ReturnType<typeof setTimeout> | undefined;

export const invalidate = () => {
  setStreamSeq((n) => n + 1);
  settleTimer ??= setTimeout(() => {
    settleTimer = undefined;
    setSettledStreamSeq((n) => n + 1);
  }, SETTLE_MS);
};

export function handleStreamEvent(event: StreamEvent) {
  if (event === "down") return streamLost();
  streamAlive();
  invalidate();
}

function directSource(onEvent: (event: StreamEvent) => void) {
  const source = new EventSource("/stream");
  source.onmessage = () => onEvent("event");
  source.onopen = () => onEvent("up");
  source.onerror = () => onEvent("down");
  return () => source.close();
}

export const sharedWorkerSource: StreamSource = (onEvent) => {
  if (typeof SharedWorker === "undefined") return directSource(onEvent);
  const worker = new SharedWorker(new URL("./stream.worker.ts", import.meta.url), { type: "module" });
  worker.port.onmessage = (e: MessageEvent<{ type: StreamEvent }>) => onEvent(e.data.type);
  worker.port.start();
  return () => worker.port.close();
};

export function connectStream(source: StreamSource = sharedWorkerSource) {
  return source(handleStreamEvent);
}
