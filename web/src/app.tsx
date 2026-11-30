import { lazy, Loading } from "solid-js";
import { createRouter, defineRoutes, type RouterHistory } from "@solidjs/router";
import { onSettled } from "solid-js";
import Activity from "./activity.tsx";
import { ActivityTray } from "./activity-tray.tsx";
import { BoardPage } from "./board.tsx";
import { HomePage } from "./home.tsx";
import { KeySheet } from "./key-sheet.tsx";
import { notice, watchOnline } from "./connection.ts";
import { initKeys } from "./keys.ts";
import { ConnectionBanner } from "./ui/connection-banner.tsx";

const blank = (name: string) => () => <section data-route={name} />;

const devRoutes = () => {
  const Catalogue = lazy(() => import("./catalogue.tsx"));
  return [
    {
      path: "/dev/catalogue",
      component: () => (
        <Loading>
          <Catalogue />
        </Loading>
      ),
    },
  ];
};

const routes = defineRoutes([
  ...(import.meta.env.DEV ? devRoutes() : []),
  { path: "/", component: HomePage },
  {
    path: "/tickets",
    component: () => (
      <section data-route="tickets">
        <BoardPage path="/tickets" />
      </section>
    ),
  },
  { path: "/factory", component: blank("factory") },
  { path: "/f/:feature", component: blank("feature") },
  { path: "/f/:feature/graph", component: blank("feature-graph") },
  { path: "/f/:feature/launch", component: blank("feature-launch") },
  { path: "/launch", component: blank("launch") },
  { path: "/build", component: blank("build") },
  { path: "/s/:owner/:name/:n", component: blank("session") },
  { path: "/s/:owner/:name/:n/changes", component: blank("changes") },
  { path: "/activity", component: Activity },
  { path: "/insights", component: blank("insights") },
  { path: "/ticket/:ticket/log", component: blank("log") },
  { path: "/repos", component: blank("repos") },
  { path: "/repos/:owner/:name", component: blank("repo") },
]);

export function createApp(history?: RouterHistory) {
  const Router = createRouter(history ? { routes, history } : { routes });
  return () => {
    onSettled(() => {
      initKeys();
      return watchOnline();
    });
    return (
      <Router>
        {(props) => (
          <>
            <aside id="rail">
              <KeySheet />
              <ActivityTray />
            </aside>
            <main id="main">
              <ConnectionBanner notice={notice()} />
              {props.children}
            </main>
          </>
        )}
      </Router>
    );
  };
}
