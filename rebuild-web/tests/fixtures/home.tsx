import { useState } from "react";
import { createRoot } from "react-dom/client";
import { MemoryRouter } from "react-router-dom";
import { HomePage } from "../../src/features/home/HomePage";
import { demoHomePlan, type HomeState } from "../../src/features/home/data";
import "@fontsource-variable/manrope";
import "@fontsource-variable/unbounded";
import "../../src/colors.css";
import "../../src/geometry.css";
import "../../src/style.css";
import "../../src/landing.css";
import "../../src/edition.css";
import "../../src/wide-plan.css";
import "../../src/theme.css";
import "../../src/typography.css";
import "../../src/color-states.css";

function Preview() {
  const requested = new URLSearchParams(location.search).get("state");
  const [state, setState] = useState<HomeState>(() =>
    requested === "empty" || requested === "error"
      ? { status: requested }
      : {
          status: "ready",
          plan: {
            ...demoHomePlan,
            fullPlan: {
              status: "purchased",
              href: "/plan?view=details#chapters",
            },
          },
        },
  );
  const [questionnaireOpened, setQuestionnaireOpened] = useState(false);
  return (
    <>
      <HomePage
        profile={{ displayName: "Мария", email: "reader@example.com" }}
        state={state}
        onRetry={() => setState({ status: "ready", plan: demoHomePlan })}
        onStartQuestionnaire={() => setQuestionnaireOpened(true)}
      />
      {questionnaireOpened && <p role="status">Questionnaire requested</p>}
    </>
  );
}

createRoot(document.getElementById("root")!).render(
  <MemoryRouter>
    <Preview />
  </MemoryRouter>,
);
