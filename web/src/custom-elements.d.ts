import "@solidjs/web";

declare module "@solidjs/web" {
  namespace JSX {
    interface IntrinsicElements {
      "cc-insights-chart": { mode: string; src: string; children?: JSX.Element };
    }
  }
}
