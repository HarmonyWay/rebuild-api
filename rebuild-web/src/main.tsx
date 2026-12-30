import React, { useEffect } from "react";
import { createRoot } from "react-dom/client";
import { PlanPage } from "./features/plan/PlanPage";
import { HomePage } from "./features/home/HomePage";
import { demoHomePlan, type HomeState } from "./features/home/data";
import { chapters } from "./features/plan/data";
import "@fontsource-variable/manrope";
import "@fontsource-variable/unbounded";
import "./colors.css";
import "./geometry.css";
import "./style.css";
import "./landing.css";
import "./edition.css";
import "./wide-plan.css";
import "./theme.css";
import "./typography.css";
import "./color-states.css";
import {
  BrowserRouter,
  Routes,
  Route,
  Link,
  useLocation,
} from "react-router-dom";
import { Landing } from "./Landing";
function ScrollToTop() {
  const { pathname, hash } = useLocation();
  useEffect(() => {
    if (!hash) window.scrollTo(0, 0);
  }, [pathname, hash]);
  return null;
}
function PlanState() {
  const location = useLocation();
  const params = new URLSearchParams(location.search);
  const preview = params.get("state");
  const state: HomeState =
    !preview || preview === "ready"
      ? { status: "ready", plan: demoHomePlan }
      : {
          status:
            preview === "loading"
              ? "loading"
              : preview === "empty"
                ? "empty"
                : "error",
        };
  const isChapterAnchor =
    location.hash === "#chapters" ||
    location.hash === "#plan" ||
    chapters.some(
      (chapter) => location.hash === `#${chapter.id}-recommendation`,
    );
  if (
    state.status === "ready" &&
    (params.has("goal") || params.get("view") === "details" || isChapterAnchor)
  ) {
    return <PlanPage />;
  }
  return (
    <HomePage state={state} isDemo onRetry={() => window.location.reload()} />
  );
}
createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <BrowserRouter>
      <ScrollToTop />
      <Routes>
        <Route path="/" element={<Landing />} />
        <Route path="/plan" element={<PlanState />} />
        <Route
          path="*"
          element={
            <main>
              <h1>Страница не найдена</h1>
              <Link to="/">На главную</Link>
            </main>
          }
        />
      </Routes>
    </BrowserRouter>
  </React.StrictMode>,
);
import "./wide-plan.css";

import "./theme.css";
