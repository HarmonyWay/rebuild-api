import React, { useEffect } from "react";
import { createRoot } from "react-dom/client";
import { PlanPage } from "./features/plan/PlanPage";
import "@fontsource/inter/400.css";
import "@fontsource/inter/500.css";
import "@fontsource/cormorant-garamond/500.css";
import "@fontsource/cormorant-garamond/500-italic.css";
import "./style.css";
import "./landing.css";
import "./edition.css";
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
  const state = new URLSearchParams(useLocation().search).get("state");
  if (state && state !== "ready")
    return (
      <main className="state-page" aria-live="polite">
        <h1>
          {state === "loading"
            ? "Готовим вашу главу"
            : state === "empty"
              ? "Плана пока нет"
              : "Не удалось загрузить план"}
        </h1>
        <p>Демонстрационный режим</p>
        <Link className="text-link" to="/plan">
          Открыть пример плана →
        </Link>
      </main>
    );
  return <PlanPage />;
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
