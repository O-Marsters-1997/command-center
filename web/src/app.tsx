import { lazy, Loading } from "solid-js";
import { createRouter, defineRoutes, type RouterHistory } from "@solidjs/router";
import { onSettled } from "solid-js";
import { KeySheet } from "./key-sheet.tsx";
import { initKeys } from "./keys.ts";
import { FeaturePage } from "./feature/page.tsx";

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
  { path: "/", component: blank("home") },
  { path: "/tickets", component: blank("tickets") },
  { path: "/factory", component: blank("factory") },
  { path: "/f/:feature", component: () => <FeaturePage mode="board" /> },
  { path: "/f/:feature/graph", component: () => <FeaturePage mode="graph" /> },
  { path: "/f/:feature/launch", component: blank("feature-launch") },
  { path: "/launch", component: blank("launch") },
  { path: "/build", component: blank("build") },
  { path: "/s/:owner/:name/:n", component: blank("session") },
  { path: "/s/:owner/:name/:n/changes", component: blank("changes") },
  { path: "/activity", component: blank("activity") },
  { path: "/insights", component: blank("insights") },
  { path: "/ticket/:ticket/log", component: blank("log") },
  { path: "/repos", component: blank("repos") },
  { path: "/repos/:owner/:name", component: blank("repo") },
]);

export function createApp(history?: RouterHistory) {
  const Router = createRouter(history ? { routes, history } : { routes });
  return () => {
    onSettled(() => initKeys());
    return (
      <Router>
        {(props) => (
          <>
            <aside id="rail">
              <KeySheet />
            </aside>
            <main id="main">{props.children}</main>
          </>
        )}
      </Router>
    );
  };
}
