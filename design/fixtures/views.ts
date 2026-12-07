import capture from "../../apps/web/src/api/preview/fixtures.json";

console.log(JSON.stringify(Object.fromEntries(Object.entries(capture.views).map(([path, body]) => [`/api${path}`, body]))));
