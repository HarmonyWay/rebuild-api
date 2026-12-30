import { BrandLogo } from "../../BrandLogo";
import { ThemeToggle } from "../../ThemeToggle";
import { useEffect, useRef, useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { Menu, X, ArrowUpRight } from "lucide-react";
import { EditorialImage } from "../../EditorialImage";
import { chapters, type Chapter } from "./data";
export function PlanPage() {
  const location = useLocation();
  const goal = new URLSearchParams(location.search).get("goal");
  const [menu, setMenu] = useState(false);
  const burger = useRef<HTMLButtonElement>(null);
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const chapter = chapters.find((c) => c.id === goal);
    if (chapter && location.hash === "#" + chapter.id + "-recommendation")
      document.getElementById(chapter.id + "-recommendation")?.scrollIntoView();
  }, [goal, location.hash]);
  useEffect(() => {
    const media = matchMedia("(min-width:768px)");
    const close = () => setMenu(false);
    const escape = (e: KeyboardEvent) => {
      if (e.key === "Escape" && menu) {
        close();
        burger.current?.focus();
      }
    };
    media.addEventListener("change", close);
    document.addEventListener("keydown", escape);
    return () => {
      media.removeEventListener("change", close);
      document.removeEventListener("keydown", escape);
    };
  }, [menu]);
  return (
    <div className="plan-page wide-plan">
      <header>
        <Link className="logo" to="/">
          <BrandLogo />
        </Link>
        <nav className={menu ? "visible" : ""} aria-label="Основная навигация">
          <a href="#plan" aria-current="page" onClick={() => setMenu(false)}>
            План
          </a>
          {chapters.map((c) => (
            <a
              key={c.id}
              href={"#" + c.id + "-recommendation"}
              onClick={() => setMenu(false)}
            >
              {c.title}
            </a>
          ))}
        </nav>
        <ThemeToggle />
        <button
          ref={burger}
          className="burger"
          aria-label="Меню"
          aria-expanded={menu}
          onClick={() => setMenu(!menu)}
        >
          {menu ? <X /> : <Menu />}
        </button>
        <span className="edition">PERSONAL EDITION / 01</span>
      </header>
      <main id="plan">
        <PlanCover />
        <PlanContents />
        {chapters.map((c, i) => (
          <PlanChapterSpread
            key={c.id}
            chapter={c}
            index={i}
            selected={goal === c.id}
          />
        ))}
        <FullPlanOffer onOpen={() => dialog.current?.showModal()} />
        <section className="plan-ending">
          <span className="label">ФИЛОСОФИЯ REBUILD</span>
          <h2>
            В своём ритме.
            <br />
            <em>Своими шагами.</em>
          </h2>
        </section>
      </main>
      <footer>
        <Link className="logo" to="/">
          <BrandLogo />
        </Link>
        <span>Пример плана · Без оплаты</span>
      </footer>
      <dialog ref={dialog} aria-label="Полный план">
        <button
          className="close"
          aria-label="Закрыть"
          onClick={() => dialog.current?.close()}
        >
          <X />
        </button>
        <span className="label">ПОЛНЫЙ ПЛАН</span>
        <h2>От совета к системе.</h2>
        <p>
          Подробные последовательности ухода, инструкции для мастера, сочетания
          одежды и план привычек.
        </p>
        <p>
          Это демонстрация. Оплата пока не подключена. Все бесплатные главы
          доступны без покупки.
        </p>
        <button
          className="cta primary-button"
          onClick={() => dialog.current?.close()}
        >
          Вернуться к плану
        </button>
      </dialog>
    </div>
  );
}
function PlanCover() {
  return (
    <section className="plan-cover hero">
      <div className="plan-cover-copy">
        <span className="label">ПРИМЕР ПЛАНА / PERSONAL EDITION</span>
        <h1>
          Ваш план
          <br />
          <em>готов.</em>
        </h1>
        <p>
          Простой уход. Естественная текстура.
          <br />
          Стиль, в котором удобно жить.
        </p>
        <dl className="profile-context">
          <div>
            <dt>ЦЕЛЬ</dt>
            <dd>Удобство каждый день</dd>
          </div>
          <div>
            <dt>УХОД</dt>
            <dd>Минимум понятных шагов</dd>
          </div>
          <div>
            <dt>СТИЛЬ</dt>
            <dd>Спокойная повседневная база</dd>
          </div>
        </dl>
        <a className="outline-button" href="#chapters">
          Открыть главы ↓
        </a>
      </div>
      <EditorialImage
        src="/images/hero.webp"
        width="768"
        height="1024"
        alt="Художественная иллюстрация персонального издания"
        fetchPriority="high"
        sizes="(max-width:767px) 100vw, 55vw"
      />
    </section>
  );
}
function PlanContents() {
  return (
    <section className="plan-contents" id="chapters" aria-label="Оглавление">
      {chapters.map((c, i) => (
        <a key={c.id} href={"#" + c.id + "-recommendation"}>
          <span>0{i + 1}</span>
          {c.title}
          <ArrowUpRight size={20} />
        </a>
      ))}
    </section>
  );
}
function PlanChapterSpread({
  chapter: c,
  index,
  selected,
}: {
  chapter: Chapter;
  index: number;
  selected: boolean;
}) {
  return (
    <section
      className={
        "plan-spread spread-" + index + (selected ? " selected-goal" : "")
      }
      id={c.id + "-recommendation"}
    >
      <div className="spread-photo">
        <EditorialImage
          src={"/images/" + c.image + ".webp"}
          width="900"
          height="1000"
          loading="lazy"
          alt={c.title}
          sizes="(max-width:767px) 100vw, 55vw"
        />
      </div>
      <div className="spread-copy">
        <span className="label">
          ГЛАВА 0{index + 1} / БЕСПЛАТНЫЕ РЕКОМЕНДАЦИИ
        </span>
        {selected && <span className="selected-goal-label">ВЫ ВЫБРАЛИ</span>}
        <h2>{c.title}</h2>
        <p className="spread-intro">{c.explanation}</p>
        <ol>
          {c.steps.map((step, i) => (
            <li key={step}>
              <span>0{i + 1}</span>
              <p>{step}</p>
            </li>
          ))}
        </ol>
        <div className="chapter-today">
          <span className="label">СЕГОДНЯ</span>
          <p>{c.today}</p>
        </div>
        <a className="text-link" href="#chapters">
          К оглавлению ↑
        </a>
      </div>
    </section>
  );
}
function FullPlanOffer({ onOpen }: { onOpen: () => void }) {
  return (
    <section className="full-plan-offer">
      <div>
        <span className="label">СЛЕДУЮЩАЯ ГЛАВА</span>
        <h2>
          Больше
          <br />
          <em>конкретики.</em>
        </h2>
        <p>
          Первый шаг уже у вас. Дальше — последовательность, которую удобно
          держать под рукой.
        </p>
      </div>
      <div>
        <div className="offer-comparison">
          <section>
            <h3>В бесплатном плане</h3>
            <p>Базовый порядок ухода и одно действие на сегодня.</p>
          </section>
          <section>
            <h3>В полном плане</h3>
            <p>
              Подробная утренняя и вечерняя последовательность, инструкции для
              мастера, сочетания одежды и план привычек.
            </p>
          </section>
        </div>
        <button className="cta primary-button" onClick={onOpen}>
          Открыть полный план <ArrowUpRight size={20} />
        </button>
        <p className="offer-note">
          Демонстрация возможностей. Оплата не подключена.
        </p>
      </div>
    </section>
  );
}
