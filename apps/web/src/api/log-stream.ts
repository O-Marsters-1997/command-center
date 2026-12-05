import { previewing } from "./client.ts";

export function openLogStream(path: string, onLine: (data: string) => void, onRun: () => void): () => void {
  if (previewing()) return () => {};
  const source = new EventSource(path);
  source.onmessage = (e) => onLine(e.data);
  source.addEventListener("run", onRun);
  return () => source.close();
}
