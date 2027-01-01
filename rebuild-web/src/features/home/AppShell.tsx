import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useLocation } from "react-router-dom";
import {
  CalendarDays,
  CircleCheck,
  Droplet,
  Home,
  Menu,
  Scissors,
  Shirt,
  UserRound,
  X,
} from "lucide-react";
import { BrandLogo } from "../../BrandLogo";
import { ThemeToggle } from "../../ThemeToggle";
import { NavItem } from "../../components/ui";
import { recommendationHref, type HomeProfile } from "./data";

export function AppShell({
  profile,
  onProfile,
  children,
}: {
  profile?: HomeProfile | null;
  onProfile: () => void;
  children: ReactNode;
}) {
  const location = useLocation();
  const base = location.pathname === "/demo" ? "/demo" : "/plan";
  const params = new URLSearchParams(location.search);
  const goal = params.get("goal");
  const details =
    params.get("view") === "details" ||
    ["#chapters", "#plan"].includes(location.hash);
  const [menu, setMenu] = useState(false);
  const menuButton = useRef<HTMLButtonElement>(null);
  const mobileNav = useRef<HTMLDivElement>(null);
  const closeMenu = () => {
    setMenu(false);
    if (menu) menuButton.current?.focus();
  };
  useEffect(() => {
    if (!menu) return;
    mobileNav.current?.querySelector<HTMLAnchorElement>("a")?.focus();
    const dismiss = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setMenu(false);
        menuButton.current?.focus();
      }
    };
    const media = matchMedia("(min-width: 1024px)");
    const resize = () => setMenu(false);
    document.addEventListener("keydown", dismiss);
    media.addEventListener("change", resize);
    return () => {
      document.removeEventListener("keydown", dismiss);
      media.removeEventListener("change", resize);
    };
  }, [menu]);

  const navigation = (
    <nav className="app-shell__nav" aria-label="Разделы приложения">
      <NavItem to={base} active={!goal && !details} onClick={closeMenu}>
        <Home size={20} aria-hidden="true" />
        Обзор
      </NavItem>
      <NavItem
        to={`${base}?view=details#chapters`}
        active={!goal && details}
        onClick={closeMenu}
      >
        <CalendarDays size={20} aria-hidden="true" />
        Мой план
      </NavItem>
      <NavItem
        to={recommendationHref("skin", base)}
        active={goal === "skin"}
        onClick={closeMenu}
      >
        <Droplet size={20} aria-hidden="true" />
        Уход за кожей
      </NavItem>
      <NavItem
        to={recommendationHref("hair", base)}
        active={goal === "hair"}
        onClick={closeMenu}
      >
        <Scissors size={20} aria-hidden="true" />
        Стрижка
      </NavItem>
      <NavItem
        to={recommendationHref("style", base)}
        active={goal === "style"}
        onClick={closeMenu}
      >
        <Shirt size={20} aria-hidden="true" />
        Гардероб
      </NavItem>
      <NavItem
        to={recommendationHref("habits", base)}
        active={goal === "habits"}
        onClick={closeMenu}
      >
        <CircleCheck size={20} aria-hidden="true" />
        Привычки
      </NavItem>
    </nav>
  );
  return (
    <div className="home-app">
      <a className="app-shell__skip" href="#home-content">
        К содержимому
      </a>
      <div className="app-shell">
        <aside className="app-shell__sidebar" aria-label="Боковая панель">
          <Link
            className="app-shell__brand"
            to="/"
            aria-label="rebuild. — на главную"
          >
            <BrandLogo />
          </Link>
          {navigation}
          <div className="app-shell__account">
            <ThemeToggle />
            <button className="app-shell__profile" onClick={onProfile}>
              <UserRound size={20} aria-hidden="true" />
              <span>{profile?.displayName?.trim() || "Профиль"}</span>
            </button>
          </div>
        </aside>
        <header className="app-shell__mobile-header">
          <Link
            className="app-shell__brand"
            to="/"
            aria-label="rebuild. — на главную"
          >
            <BrandLogo />
          </Link>
          <button
            className="app-shell__icon-button"
            onClick={onProfile}
            aria-label="Профиль"
          >
            <UserRound size={21} />
          </button>
          <button
            ref={menuButton}
            className="app-shell__icon-button"
            aria-label={menu ? "Закрыть меню" : "Открыть меню"}
            aria-expanded={menu}
            aria-controls="home-mobile-menu"
            onClick={() => setMenu(!menu)}
          >
            {menu ? <X size={22} /> : <Menu size={22} />}
          </button>
        </header>
        <div
          ref={mobileNav}
          id="home-mobile-menu"
          className="app-shell__mobile-menu"
          hidden={!menu}
        >
          {navigation}
          <ThemeToggle />
        </div>
        <main className="app-shell__content" id="home-content" tabIndex={-1}>
          {children}
        </main>
      </div>
    </div>
  );
}
