import capture from "../../apps/web/src/api/preview/fixtures.json";
import { sessionViews } from "./session.ts";

const views = { ...capture.views, ...sessionViews };

console.log(JSON.stringify(Object.fromEntries(Object.entries(views).map(([path, body]) => [`/api${path}`, body]))));
