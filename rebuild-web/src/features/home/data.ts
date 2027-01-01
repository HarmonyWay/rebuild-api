import { chapters, type GoalId } from "../plan/data";

export type HomeProfile = { displayName?: string; email?: string };
export type HomeRecommendation = {
  id: GoalId;
  title: string;
  summary: string;
  image: string;
};
export type HomePlan = {
  nextStep: { goal: GoalId; description: string; label: string };
  focus: { description: string; tag: string };
  recommendations: HomeRecommendation[];
  fullPlan: { status: "preview" } | { status: "purchased"; href: string };
};
export type HomeState =
  | { status: "loading" }
  | { status: "empty" }
  | { status: "error" }
  | { status: "ready"; plan: HomePlan };

const summaries: Record<GoalId, string> = {
  skin: "Мягкое очищение, крем и SPF.",
  hair: "Средняя длина, естественная текстура.",
  style: "Нейтральная база и 2–3 сочетания.",
  habits: "Выбери одно действие на сегодня.",
};

/** Explicit UI example; no API response or authenticated profile is simulated. */
export const demoHomePlan: HomePlan = {
  nextStep: {
    goal: "skin",
    description: "Утром: очищение, увлажнение и SPF.",
    label: "Открыть уход",
  },
  focus: {
    description: "Простой уход без лишних покупок",
    tag: "Повседневный стиль",
  },
  recommendations: chapters.map(({ id, title, image }) => ({
    id,
    title,
    image,
    summary: summaries[id],
  })),
  fullPlan: { status: "preview" },
};

export const recommendationHref = (goal: GoalId, base = "/plan") =>
  `${base}?goal=${goal}#${goal}-recommendation`;
