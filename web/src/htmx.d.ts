declare global {
  interface Window {
    htmx?: {
      process: (el: Element) => void;
      ajax: (verb: string, path: string, context: { target: string; select: string; swap: string }) => Promise<void>;
    };
  }
}
export {};
