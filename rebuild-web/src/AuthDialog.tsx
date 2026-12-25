import { useState, type RefObject } from "react";
import { Link } from "react-router-dom";
export function AuthDialog({
  dialog,
}: {
  dialog: RefObject<HTMLDialogElement | null>;
}) {
  const [mode, setMode] = useState(false);
  const [show, setShow] = useState(false);
  const [message, setMessage] = useState("");
  return (
    <dialog ref={dialog} aria-label="Вход в Rebuild">
      <button
        className="close"
        aria-label="Закрыть"
        onClick={() => dialog.current?.close()}
      >
        ×
      </button>{" "}
      <section className="auth-panel">
        <span className="label">ВАША ИСТОРИЯ НАЧИНАЕТСЯ ЗДЕСЬ</span>
        <h1>
          Ваша персональная
          <br />
          <em>глава.</em>
        </h1>
        <p>
          Уход, стиль и небольшие привычки.
          <br />
          План, в котором есть место именно вам.
        </p>
        <div className="auth-tabs">
          <button
            aria-pressed={!mode}
            onClick={() => {
              setMode(false);
              setMessage("");
            }}
          >
            Войти
          </button>
          <button
            aria-pressed={mode}
            onClick={() => {
              setMode(true);
              setMessage("");
            }}
          >
            Создать аккаунт
          </button>
        </div>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const data = new FormData(e.currentTarget);
            const password = String(data.get("password"));
            if (
              mode &&
              (Array.from(password).length < 8 ||
                new TextEncoder().encode(password).length > 72)
            ) {
              setMessage("Пароль: минимум 8 символов и максимум 72 байта.");
              return;
            }
            setMessage(
              "Это демонстрация. Данные не отправлены. Посмотрите пример плана ниже.",
            );
          }}
        >
          <label htmlFor="email">Электронная почта</label>
          <input
            id="email"
            name="email"
            type="email"
            autoComplete="email"
            required
            placeholder="you@example.com"
          />
          <label htmlFor="password">Пароль</label>
          <div className="password-field">
            <input
              id="password"
              name="password"
              type={show ? "text" : "password"}
              autoComplete={mode ? "new-password" : "current-password"}
              required
            />
            <button
              type="button"
              aria-pressed={show}
              onClick={() => setShow(!show)}
            >
              {show ? "Скрыть" : "Показать"}
            </button>
          </div>
          <button className="cta auth-submit">
            {mode ? "Создать аккаунт" : "Продолжить"} <span>↗</span>
          </button>
          <p role="status">{message}</p>
        </form>
        <p className="demo-note">
          Демонстрация интерфейса: данные не отправляются.
        </p>
        <Link className="text-link" to="/plan">
          Открыть пример бесплатно →
        </Link>
      </section>
    </dialog>
  );
}
