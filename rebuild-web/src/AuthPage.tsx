import { useRef, useState, type FormEvent } from "react";
import { Link, useLocation } from "react-router-dom";
import { Eye, EyeOff } from "lucide-react";
import { BrandLogo } from "./BrandLogo";
import { Button } from "./components/ui";
import { api, errorMessage, type User } from "./api";
import "./auth.css";

export function AuthPage({
  register = false,
  onSuccess,
}: {
  register?: boolean;
  onSuccess: (user: User) => void;
}) {
  const [visible, setVisible] = useState(false);
  const [confirmVisible, setConfirmVisible] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const submitting = useRef(false);
  const { search } = useLocation();
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting.current) return;
    const form = new FormData(event.currentTarget);
    const email = String(form.get("email")).trim();
    const password = String(form.get("password"));
    if (register && password !== form.get("confirm")) {
      setError("Пароли не совпадают.");
      return;
    }
    if (
      register &&
      (Array.from(password).length < 8 ||
        Array.from(password).length > 72 ||
        new TextEncoder().encode(password).length > 72)
    ) {
      setError("Пароль: от 8 до 72 символов и не более 72 байт.");
      return;
    }
    submitting.current = true;
    setBusy(true);
    setError("");
    try {
      onSuccess(
        await api<User>(register ? "/auth/register" : "/auth/login", "POST", {
          email,
          password,
          timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
        }),
      );
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      submitting.current = false;
      setBusy(false);
    }
  }
  return (
    <div className="auth-page">
      <aside className="auth-brand">
        <BrandLogo />
        <div className="auth-brand__content">
          <div className="auth-motif" aria-hidden="true">
            <i />
            <i />
            <i />
            <i />
          </div>
          <h2>
            В своём
            <br />
            <span>ритме.</span>
          </h2>
          <p>
            Твой персональный план ухода,
            <br />
            стиля и ежедневных привычек.
          </p>
        </div>
        <p className="auth-brand__footer">
          Стрижка / Кожа / Гардероб / Привычки
        </p>
      </aside>
      <Link className="auth-mobile-brand" to="/login">
        <BrandLogo />
      </Link>
      <main className="auth-panel-new">
        <div className="auth-form">
          <h1>{register ? "Создать аккаунт" : "С возвращением."}</h1>
          <p>
            {register
              ? "Создай свой персональный план."
              : "Войди, чтобы продолжить свой план."}
          </p>
          <form
            onSubmit={submit}
            aria-busy={busy}
            aria-describedby={error ? "auth-error" : undefined}
          >
            <label htmlFor="email">Электронная почта</label>
            <input
              id="email"
              name="email"
              type="email"
              autoComplete="email"
              required
              placeholder="name@example.com"
              disabled={busy}
            />
            <label htmlFor="password">Пароль</label>
            <div className="auth-password">
              <input
                id="password"
                name="password"
                type={visible ? "text" : "password"}
                autoComplete={register ? "new-password" : "current-password"}
                aria-describedby={register ? "password-hint" : undefined}
                required
                placeholder={register ? "Придумайте пароль" : "Введите пароль"}
                disabled={busy}
              />
              <button
                type="button"
                aria-label={visible ? "Скрыть пароль" : "Показать пароль"}
                aria-pressed={visible}
                onClick={() => setVisible(!visible)}
              >
                {visible ? <EyeOff size={20} /> : <Eye size={20} />}
              </button>
            </div>
            {register && (
              <small id="password-hint" className="auth-password-hint">
                От 8 до 72 символов, не более 72 байт.
              </small>
            )}
            {register && (
              <>
                <label htmlFor="confirm">Повторите пароль</label>
                <div className="auth-password">
                  <input
                    id="confirm"
                    name="confirm"
                    type={confirmVisible ? "text" : "password"}
                    autoComplete="new-password"
                    required
                    placeholder="Введите пароль ещё раз"
                    disabled={busy}
                  />
                  <button
                    type="button"
                    aria-label={
                      confirmVisible
                        ? "Скрыть повтор пароля"
                        : "Показать повтор пароля"
                    }
                    aria-pressed={confirmVisible}
                    onClick={() => setConfirmVisible(!confirmVisible)}
                  >
                    {confirmVisible ? <EyeOff size={20} /> : <Eye size={20} />}
                  </button>
                </div>
              </>
            )}
            <p id="auth-error" className="auth-error" role="alert">
              {error}
            </p>
            <Button type="submit" disabled={busy}>
              {busy ? "Подождите…" : register ? "Создать аккаунт" : "Войти"}
            </Button>
          </form>
          <p className="auth-switch">
            {register ? "Уже есть аккаунт?" : "Нет аккаунта?"}{" "}
            <Link to={(register ? "/login" : "/register") + search}>
              {register ? "Войти" : "Зарегистрироваться"}
            </Link>
          </p>
          <Link className="auth-demo" to="/demo">
            Посмотреть пример плана
          </Link>
        </div>
      </main>
    </div>
  );
}
