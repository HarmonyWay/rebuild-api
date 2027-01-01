import { useCallback, useEffect, useState } from "react";
import {
  Link,
  Navigate,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from "react-router-dom";
import { AuthPage } from "./AuthPage";
import { api, ApiError, errorMessage, type User } from "./api";
import { RebuildLoader } from "./RebuildLoader";
import { Button, ButtonLink } from "./components/ui";
import { HomePage } from "./features/home/HomePage";
import {
  demoHomePlan,
  type HomePlan,
  type HomeState,
} from "./features/home/data";
import { chapters } from "./features/plan/data";

type Session =
  | { status: "loading" | "error" | "anonymous" }
  | { status: "ready"; user: User };
export function safeReturnTo(value: string | null) {
  return value && /^\/plan(?:[?#].*)?$/.test(value) ? value : "/plan";
}
export function App() {
  const [session, setSession] = useState<Session>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);
  const [logoutError, setLogoutError] = useState("");
  const [logoutBusy, setLogoutBusy] = useState(false);
  const location = useLocation();
  const navigate = useNavigate();
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [location.pathname]);
  useEffect(() => {
    const controller = new AbortController();
    api<User>("/me", "GET", undefined, controller.signal)
      .then((user) => {
        if (!controller.signal.aborted) setSession({ status: "ready", user });
      })
      .catch((err) => {
        if (!controller.signal.aborted)
          setSession({
            status:
              err instanceof ApiError && err.status === 401
                ? "anonymous"
                : "error",
          });
      });
    return () => controller.abort();
  }, [attempt]);
  const expired = useCallback(() => setSession({ status: "anonymous" }), []);
  async function logout() {
    if (logoutBusy) return;
    setLogoutBusy(true);
    setLogoutError("");
    try {
      await api("/auth/logout", "POST");
      setSession({ status: "anonymous" });
    } catch (err) {
      setLogoutError(errorMessage(err));
    } finally {
      setLogoutBusy(false);
    }
  }
  const isDemo = location.pathname === "/demo";
  if (!isDemo && session.status === "loading")
    return <RebuildLoader fullscreen message="Загружаем аккаунт" />;
  if (!isDemo && session.status === "error")
    return (
      <main className="session-state">
        <h1>Не удалось проверить сессию</h1>
        <p>Проверь, что локальный сервер запущен, и попробуй ещё раз.</p>
        <Button
          onClick={() => {
            setSession({ status: "loading" });
            setAttempt((n) => n + 1);
          }}
        >
          Повторить попытку
        </Button>
        <ButtonLink to="/demo" variant="secondary">
          Посмотреть пример
        </ButtonLink>
      </main>
    );
  const user = session.status === "ready" ? session.user : null;
  const returnTo = safeReturnTo(
    new URLSearchParams(location.search).get("returnTo"),
  );
  const authPage = (register: boolean) =>
    user ? (
      <Navigate to={returnTo} replace />
    ) : (
      <AuthPage
        key={register ? "register" : "login"}
        register={register}
        onSuccess={(next) => {
          setSession({ status: "ready", user: next });
          navigate(returnTo, { replace: true });
        }}
      />
    );
  return (
    <Routes>
      <Route
        path="/"
        element={<Navigate to={user ? "/plan" : "/login"} replace />}
      />
      <Route path="/login" element={authPage(false)} />
      <Route path="/register" element={authPage(true)} />
      <Route
        path="/demo"
        element={
          <HomePage state={{ status: "ready", plan: demoHomePlan }} isDemo />
        }
      />
      <Route
        path="/plan"
        element={
          user ? (
            <AccountPlan
              key={user.id}
              user={user}
              onExpired={expired}
              onLogout={logout}
              logoutBusy={logoutBusy}
              logoutError={logoutError}
            />
          ) : (
            <Navigate
              replace
              to={`/login?returnTo=${encodeURIComponent(location.pathname + location.search + location.hash)}`}
            />
          )
        }
      />
      <Route
        path="*"
        element={
          <main className="session-state">
            <h1>Страница не найдена</h1>
            <Link to="/">На главную</Link>
          </main>
        }
      />
    </Routes>
  );
}
type PlanResponse = {
  status: string;
  content?: {
    summary: string;
    haircut: { teaser: string };
    skincare: { teaser: string };
    wardrobe: { teaser: string };
    habit?: { title: string; description: string };
  };
};
function AccountPlan({
  user,
  onExpired,
  onLogout,
  logoutBusy,
  logoutError,
}: {
  user: User;
  onExpired: () => void;
  onLogout: () => void;
  logoutBusy: boolean;
  logoutError: string;
}) {
  const [state, setState] = useState<HomeState>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout>;
    async function load() {
      try {
        const plan = await api<PlanResponse>(
          "/plans/current",
          "GET",
          undefined,
          controller.signal,
        );
        if (controller.signal.aborted) return;
        if (["queued", "generating"].includes(plan.status)) {
          setState({ status: "loading" });
          timer = setTimeout(load, 2000);
          return;
        }
        if (plan.status !== "ready" || !plan.content) {
          setState({ status: "error" });
          return;
        }
        const content = plan.content;
        const summaries = {
          skin: content.skincare.teaser,
          hair: content.haircut.teaser,
          style: content.wardrobe.teaser,
          habits: content.habit?.description || "",
        };
        const mapped: HomePlan = {
          nextStep: {
            goal: "skin",
            description: content.skincare.teaser,
            label: "Открыть уход",
          },
          focus: { description: content.summary, tag: "Твой план" },
          recommendations: chapters
            .filter((c) => summaries[c.id])
            .map((c) => ({
              id: c.id,
              title:
                c.id === "habits" ? content.habit?.title || c.title : c.title,
              image: c.image,
              summary: summaries[c.id],
            })),
          fullPlan: { status: "preview" },
        };
        setState({ status: "ready", plan: mapped });
      } catch (err) {
        if (controller.signal.aborted) return;
        if (err instanceof ApiError && err.status === 401) onExpired();
        else
          setState({
            status:
              err instanceof ApiError && err.code === "plan_not_found"
                ? "empty"
                : "error",
          });
      }
    }
    void load();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, [user.id, attempt, onExpired]);
  return (
    <HomePage
      state={state}
      profile={{ email: user.email }}
      onRetry={() => setAttempt((n) => n + 1)}
      onLogout={onLogout}
      logoutBusy={logoutBusy}
      logoutError={logoutError}
    />
  );
}
