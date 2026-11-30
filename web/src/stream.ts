import { createRoot, createSignal } from "solid-js";

export type StreamSource = (onChange: () => void) => () => void;

const [streamSeq, setStreamSeq] = createRoot(() => createSignal(0));
export { streamSeq };

export const invalidate = () => setStreamSeq((n) => n + 1);

function directSource(onChange: () => void) {
  const source = new EventSource("/stream");
  source.onmessage = onChange;
  source.onopen = onChange;
  return () => source.close();
}

export const sharedWorkerSource: StreamSource = (onChange) => {
  if (typeof SharedWorker === "undefined") return directSource(onChange);
  const worker = new SharedWorker(new URL("./stream-worker.ts", import.meta.url), { type: "module" });
  worker.port.onmessage = () => onChange();
  worker.port.start();
  return () => worker.port.close();
};

export function connectStream(source: StreamSource = sharedWorkerSource) {
  return source(invalidate);
}
