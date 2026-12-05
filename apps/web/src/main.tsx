import { render } from "@solidjs/web";
import "@cc/ui/app.css";
import { createApp } from "./app.tsx";
import { startClock } from "./primitives/clock.ts";
import { previewing } from "./api/client.ts";
import { connectStream } from "./api/stream.ts";

if (!previewing()) connectStream();
startClock();

const App = createApp();
render(() => <App />, document.getElementById("app") as HTMLElement);
