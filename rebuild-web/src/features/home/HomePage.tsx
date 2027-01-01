import { useEffect, useRef } from "react";
import { Link, useLocation } from "react-router-dom";
import { chapters } from "../plan/data";
import { X, UserRound } from "lucide-react";
import { EditorialImage } from "../../EditorialImage";
import { RebuildLoader } from "../../RebuildLoader";
import { BentoCard, Button, ButtonLink, Chip } from "../../components/ui";
import { AppShell } from "./AppShell";
import {
  recommendationHref,
  type HomeProfile,
  type HomePlan,
  type HomeRecommendation,
  type HomeState,
} from "./data";
import "./home.css";

export interface HomePageProps {
  state: HomeState;
  profile?: HomeProfile | null;
  isDemo?: boolean;
  onRetry?: () => void;
  onStartQuestionnaire?: () => void;
  onLogout?: () => void;
  logoutBusy?: boolean;
  logoutError?: string;
}

export function HomePage({
  state,
  profile,
  isDemo = false,
  onRetry,
  onStartQuestionnaire,
  onLogout,
  logoutBusy,
  logoutError,
}: HomePageProps) {
  const location = useLocation();
  const params = new URLSearchParams(location.search);
  const requestedGoal = params.get("goal");
  const goal = chapters.some((c) => c.id === requestedGoal)
    ? requestedGoal
    : null;
  const details =
    params.get("view") === "details" ||
    Boolean(goal) ||
    [
      "#chapters",
      "#plan",
      ...chapters.map((c) => `#${c.id}-recommendation`),
    ].includes(location.hash);
  const fullPlanDialog = useRef<HTMLDialogElement>(null);
  const profileDialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    if (state.status !== "ready" || !details) return;
    document.getElementById(location.hash.slice(1))?.scrollIntoView();
  }, [location.hash, state.status, details]);
  if (state.status === "loading") {
    return (
      <RebuildLoader
        variant="dark"
        size="lg"
        fullscreen
        message="Загружаем твой план"
      />
    );
  }
  return (
    <AppShell
      profile={profile}
      onProfile={() => profileDialog.current?.showModal()}
    >
      <WelcomeHeader profile={profile} ready={state.status === "ready"} />
      {state.status === "ready" ? (
        <>
          {details ? (
            <section
              className="plan-detail-grid"
              id="chapters"
              aria-label="Рекомендации плана"
            >
              {state.plan.recommendations
                .filter((c) => !goal || c.id === goal)
                .map((c) => {
                  const demo = isDemo
                    ? chapters.find((ch) => ch.id === c.id)
                    : undefined;
                  return (
                    <BentoCard
                      className="plan-detail"
                      id={`${c.id}-recommendation`}
                      key={c.id}
                    >
                      <EditorialImage src={`/images/${c.image}.webp`} alt="" />
                      <h2>{c.title}</h2>
                      <p>{demo?.advice || c.summary}</p>
                      {demo && (
                        <>
                          <p>{demo.explanation}</p>
                          <ol>
                            {demo.steps.map((step) => (
                              <li key={step}>{step}</li>
                            ))}
                          </ol>
                          <p>{demo.today}</p>
                        </>
                      )}
                      <ButtonLink
                        to={isDemo ? "/demo" : "/plan"}
                        variant="secondary"
                      >
                        К обзору
                      </ButtonLink>
                    </BentoCard>
                  );
                })}
            </section>
          ) : (
            <>
              <HomeBento plan={state.plan} />
              <RecommendationGrid
                recommendations={state.plan.recommendations}
              />
              <FullPlanCard
                access={state.plan.fullPlan}
                onOpen={() => fullPlanDialog.current?.showModal()}
              />
            </>
          )}
        </>
      ) : (
        <BentoCard className="home-state" aria-live="polite">
          <h2 className="ui-section-title">
            {state.status === "empty"
              ? "Плана пока нет"
              : "Не удалось загрузить план"}
          </h2>
          <p>
            {state.status === "empty"
              ? "Аккаунт готов. Анкета и создание персонального плана появятся на следующем этапе. Пока можно посмотреть пример."
              : "Попробуй ещё раз. Твои рекомендации останутся доступны, когда план загрузится."}
          </p>
          {state.status === "empty" && onStartQuestionnaire && (
            <Button onClick={onStartQuestionnaire}>Пройти анкету</Button>
          )}
          {state.status === "error" && onRetry && (
            <Button onClick={onRetry}>Повторить попытку</Button>
          )}
          {state.status === "empty" && (
            <ButtonLink to="/demo" variant="secondary">
              Посмотреть пример плана
            </ButtonLink>
          )}
        </BentoCard>
      )}
      {isDemo && (
        <p className="home-demo-note">
          Пример плана · Демонстрационные данные ·{" "}
          <Link to="/plan">Мой аккаунт</Link>
        </p>
      )}
      <dialog
        ref={fullPlanDialog}
        className="home-dialog"
        aria-labelledby="full-plan-dialog-title"
      >
        <button
          className="home-dialog__close"
          aria-label="Закрыть"
          onClick={() => fullPlanDialog.current?.close()}
        >
          <X size={22} />
        </button>
        <h2 className="ui-section-title" id="full-plan-dialog-title">
          От совета к системе
        </h2>
        <p>
          Подбор средств, референсы стрижек и готовые сочетания — в подробном
          плане.
        </p>
        <p>
          {isDemo ? "Это демонстрация. " : ""}Оплата пока не подключена.
          Бесплатные рекомендации уже доступны.
        </p>
        <Button onClick={() => fullPlanDialog.current?.close()}>
          Вернуться к рекомендациям
        </Button>
      </dialog>
      <dialog
        ref={profileDialog}
        className="home-dialog"
        aria-labelledby="profile-dialog-title"
      >
        <button
          className="home-dialog__close"
          aria-label="Закрыть"
          onClick={() => profileDialog.current?.close()}
        >
          <X size={22} />
        </button>
        <UserRound size={28} aria-hidden="true" />
        <h2 className="ui-section-title" id="profile-dialog-title">
          {profile?.displayName?.trim() || "Профиль"}
        </h2>
        {profile?.email && <p>{profile.email}</p>}
        {onLogout && (
          <Button onClick={onLogout} disabled={logoutBusy}>
            {logoutBusy ? "Выходим…" : "Выйти из аккаунта"}
          </Button>
        )}
        {logoutError && <p role="alert">{logoutError}</p>}
        {!profile && (
          <p>
            Сейчас открыт пример плана. Войти в аккаунт можно на главной
            странице.
          </p>
        )}
        <ButtonLink to="/" variant="secondary">
          На главную
        </ButtonLink>
      </dialog>
    </AppShell>
  );
}

export function WelcomeHeader({
  profile,
  ready,
}: {
  profile?: HomeProfile | null;
  ready: boolean;
}) {
  const name = profile?.displayName?.trim();
  return (
    <div className="home-welcome">
      <h1 className="ui-page-title">{name ? `Привет, ${name}!` : "Привет!"}</h1>
      <p>
        {ready
          ? "Твой персональный план готов."
          : "Твой план начинается с тебя."}
      </p>
    </div>
  );
}

export function HomeBento({ plan }: { plan: HomePlan }) {
  const { pathname } = useLocation();
  return (
    <div className="home-bento">
      <BentoCard
        tone="brand"
        className="home-next-step"
        aria-labelledby="next-step-title"
      >
        <h2 className="ui-section-title" id="next-step-title">
          Начни с малого
        </h2>
        <p>{plan.nextStep.description}</p>
        <ButtonLink
          to={recommendationHref(plan.nextStep.goal, pathname)}
          variant="dark"
        >
          {plan.nextStep.label}
        </ButtonLink>
      </BentoCard>
      <BentoCard
        tone="muted"
        className="home-focus"
        aria-labelledby="focus-title"
      >
        <h2 className="ui-section-title" id="focus-title">
          Твой фокус
        </h2>
        <p>{plan.focus.description}</p>
        <Chip>{plan.focus.tag}</Chip>
      </BentoCard>
    </div>
  );
}

export function RecommendationGrid({
  recommendations,
}: {
  recommendations: HomeRecommendation[];
}) {
  return (
    <section
      className="home-recommendations"
      aria-labelledby="recommendations-title"
    >
      <h2 className="ui-section-title" id="recommendations-title">
        Твои рекомендации
      </h2>
      <div className="home-recommendations__grid">
        {recommendations.map((recommendation) => (
          <RecommendationCard
            key={recommendation.id}
            recommendation={recommendation}
          />
        ))}
      </div>
    </section>
  );
}

export function RecommendationCard({
  recommendation,
}: {
  recommendation: HomeRecommendation;
}) {
  const { pathname } = useLocation();
  return (
    <Link
      className="home-recommendation"
      to={recommendationHref(recommendation.id, pathname)}
      aria-labelledby={`${recommendation.id}-card-title`}
    >
      <div className="home-recommendation__copy">
        <h3 className="ui-card-title" id={`${recommendation.id}-card-title`}>
          {recommendation.title}
        </h3>
        <p>{recommendation.summary}</p>
      </div>
      <EditorialImage
        src={`/images/${recommendation.image}.webp`}
        alt=""
        width={320}
        height={260}
        sizes="(max-width: 767px) 30vw, (max-width: 1023px) 20vw, 240px"
      />
    </Link>
  );
}

export function FullPlanCard({
  access,
  onOpen,
}: {
  access: HomePlan["fullPlan"];
  onOpen: () => void;
}) {
  const purchased = access.status === "purchased";
  return (
    <BentoCard
      tone="inverse"
      className="home-full-plan"
      aria-labelledby="full-plan-title"
    >
      <div>
        <h2 className="ui-card-title" id="full-plan-title">
          {purchased ? "Твой полный план" : "Больше конкретики"}
        </h2>
        <p>
          {purchased
            ? "Подробные рекомендации уже доступны. Возвращайся к ним в своём ритме."
            : "Подробный подбор средств, референсы стрижек и готовые сочетания."}
        </p>
      </div>
      {purchased ? (
        <ButtonLink to={access.href}>Открыть полный план</ButtonLink>
      ) : (
        <Button onClick={onOpen}>Открыть полный план</Button>
      )}
    </BentoCard>
  );
}
