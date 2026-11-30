import { render } from "@solidjs/web";
import "../app.css";
import { createApp } from "./app.tsx";

const App = createApp();
render(() => <App />, document.getElementById("app") as HTMLElement);
