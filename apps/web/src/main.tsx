import { render } from "@solidjs/web";
import "@cc/ui/app.css";
import { createApp } from "./app.tsx";
import { startClock } from "./clock.ts";
import { connectStream } from "./stream.ts";

connectStream();
startClock();

const App = createApp();
render(() => <App />, document.getElementById("app") as HTMLElement);
