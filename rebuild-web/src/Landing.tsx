import { BrandLogo } from "./BrandLogo";
import { ThemeToggle } from "./ThemeToggle";
import { useRef, useState } from "react";
import { Link } from "react-router-dom";
import { EditorialImage } from "./EditorialImage";
import { AuthDialog } from "./AuthDialog";
import { chapters, type GoalId } from "./features/plan/data";
export function Landing() {
  const [selected, setSelected] = useState<GoalId | null>(null);
  const dialog = useRef<HTMLDialogElement>(null);
  const chapter = chapters.find((c) => c.id === selected);
  return (
    <div className="edition-page">
      <GuestHeader onLogin={() => dialog.current?.showModal()} />
      <main>
        <section className="edition-intro">
          <span className="label">REBUILD / THE PERSONAL EDITION</span>
          <h1>
            Соберите свою
            <br />
            <em>следующую главу.</em>
          </h1>
          <p>Уход, стрижка, гардероб и привычки — с понятным первым шагом.</p>
          <span className="choose-label">01 / ВЫБЕРИТЕ НАПРАВЛЕНИЕ ↓</span>
        </section>
        <div className="edition-workspace">
          <section
            className={"goal-cover " + (selected ? "has-selection" : "")}
            aria-label="Выберите направление"
          >
            {chapters.map((c, i) => (
              <GoalPhotoButton
                key={c.id}
                id={c.id}
                selected={selected === c.id}
                onSelect={setSelected}
                index={i}
              />
            ))}
          </section>
          <section
            className="goal-preview"
            aria-live="polite"
            aria-atomic="true"
          >
            {chapter ? (
              <>
                <span className="label">02 / ПРИМЕР ПОЛЬЗЫ</span>
                <h2>{chapter.title}</h2>
                <p>{chapter.advice}</p>
                <div className="example-note">
                  Это пример. Персональный результат появится после анкеты.
                </div>
                <Link
                  className="cta primary-button"
                  to={
                    "/plan?goal=" +
                    chapter.id +
                    "#" +
                    chapter.id +
                    "-recommendation"
                  }
                >
                  Посмотреть пример плана ↗
                </Link>
              </>
            ) : (
              <>
                <span className="label">ВАША ТОЧКА ОТСЧЁТА</span>
                <h2>
                  Начните
                  <br />с <em>интереса.</em>
                </h2>
                <p>
                  Выберите фотографию — покажем конкретную рекомендацию и
                  небольшой шаг на сегодня.
                </p>
                <span className="preview-number">04</span>
                <p className="small">направления. Один ваш ритм.</p>
              </>
            )}
          </section>
        </div>
        <section className="edition-bottom">
          <span>
            Небольшие шаги.
            <br />
            <em>Большое значение.</em>
          </span>
          <Link className="outline-button" to="/plan">
            Посмотреть весь пример →
          </Link>
        </section>
      </main>
      <footer>
        <span>REBUILD · PERSONAL EDITION</span>
        <span>Демонстрация продукта · Без оплаты</span>
      </footer>
      <AuthDialog dialog={dialog} />
    </div>
  );
}
function GuestHeader({ onLogin }: { onLogin: () => void }) {
  return (
    <header className="guest-header">
      <Link className="logo" to="/">
        <BrandLogo />
      </Link>
      <Link className="example-link" to="/plan">
        Пример плана ↗
      </Link>
      <ThemeToggle />
      <button className="outline-button" onClick={onLogin}>
        Войти
      </button>
    </header>
  );
}
function GoalPhotoButton({
  id,
  selected,
  onSelect,
  index,
}: {
  id: GoalId;
  selected: boolean;
  onSelect: (id: GoalId) => void;
  index: number;
}) {
  const c = chapters.find((c) => c.id === id)!;
  return (
    <button
      className={"goal-photo goal-photo-" + index}
      aria-pressed={selected}
      onClick={() => onSelect(id)}
      style={{ animationDelay: `${index * 100}ms` }}
    >
      <EditorialImage
        src={"/images/" + c.image + ".webp"}
        alt=""
        sizes="(max-width:767px) 45vw, 30vw"
      />
      <span className="photo-index">0{index + 1}</span>
      <span className="photo-label">
        {c.title}
        <span aria-hidden="true">↗</span>
      </span>
      {selected && <span className="selected-label">ВЫБРАНО</span>}
    </button>
  );
}
