import { useState } from "react";
import { Moon, Sun } from "lucide-react";
type Theme = "light" | "dark";
export function ThemeToggle() {
  const [theme, setTheme] = useState<Theme>(() =>
    document.documentElement.dataset.theme === "dark" ? "dark" : "light",
  );
  const toggle = () => {
    const next = theme === "light" ? "dark" : "light";
    document.documentElement.dataset.theme = next;
    setTheme(next);
    try {
      localStorage.setItem("rebuild-theme", next);
    } catch {
      /* Theme still works when storage is unavailable. */
    }
  };
  return (
    <button
      type="button"
      className="theme-toggle"
      onClick={toggle}
      aria-label={
        theme === "light" ? "Включить тёмную тему" : "Включить светлую тему"
      }
      aria-pressed={theme === "dark"}
      title={theme === "light" ? "Тёмная тема" : "Светлая тема"}
    >
      {theme === "light" ? <Moon size={19} /> : <Sun size={19} />}
      <span>{theme === "light" ? "Тёмная" : "Светлая"}</span>
    </button>
  );
}
