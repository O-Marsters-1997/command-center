import { activityViews } from "./activity.ts";
import { shellViews } from "./chrome.ts";
import { factoryViews } from "./factory.ts";
import { featureViews } from "./feature.ts";
import { homeViews } from "./home.ts";
import { insightsViews } from "./insights.ts";
import { loadPrototype } from "./prototype.ts";
import { reposViews } from "./repos.ts";
import { sessionViews } from "./session.ts";
import { settingsViews } from "./settings.ts";
import { ticketsViews } from "./tickets.ts";

const proto = loadPrototype();

const pages = [
  "/",
  "/tickets",
  "/factory",
  "/activity",
  "/insights",
  "/repos",
  "/f/talk",
  "/f/talk/board",
  "/f/talk/launch",
  "/s/olly/command-center/212",
  "/s/olly/command-center/212/changes",
];

const views: Record<string, unknown> = {
  ...shellViews(proto, pages),
  ...homeViews(proto),
  ...activityViews(proto),
  ...ticketsViews(proto),
  ...factoryViews(proto),
  ...insightsViews(proto),
  ...reposViews(proto),
  ...featureViews(proto),
  ...sessionViews(proto),
  ...settingsViews(proto),
};

console.log(JSON.stringify(Object.fromEntries(Object.entries(views).map(([path, body]) => [`/api${path}`, body]))));
