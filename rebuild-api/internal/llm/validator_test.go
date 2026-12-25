package llm

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/HarmonyWay/rebuild-api/internal/plans"
)

const validPlanJSON = `{
  "summary": "Твоя комбинированная кожа и прямые волосы — отличная база: достаточно простой рутины и аккуратной стрижки.",
  "haircut": {
    "teaser": "Покажи барберу фото текстурированного кропа — он идёт овальному лицу.",
    "details": "Полная инструкция для барбера: текстурированный кроп, длина сверху 4-6 см, переход средний. Укладка: матовая глина на подсушенные волосы, 30 секунд.",
    "image_ids": ["img-hair-1"]
  },
  "skincare": {
    "teaser": "Начни вечером с гидрофильного геля и ниацинамида 5%.",
    "details": "Утро: гель для умывания, ниацинамид 5%, лёгкий крем, SPF 30. Вечер: гель, ниацинамид, крем. Гликолевую кислоту 5% — дважды в неделю вечером вместо ниацинамида.",
    "image_ids": ["img-skin-1"]
  },
  "wardrobe": {
    "teaser": "Белая базовая футболка плотного трикотажа — первое пополнение капсулы.",
    "details": "Капсула на 7 вещей: белая и чёрная футболка, тёмные прямые джинсы, рубашка-овершот оливкового цвета, чёрные кеды, тёмно-синяя толстовка, ремень. Все сочетаются между собой.",
    "image_ids": ["img-ward-1"]
  },
  "habits": [
    {"key": "skincare_am", "title": "Утренняя рутина", "description": "Умывание, ниацинамид, крем, SPF.", "frequency": "daily_morning"},
    {"key": "skincare_pm", "title": "Вечерняя рутина", "description": "Умывание, ниацинамид, крем.", "frequency": "daily_evening"},
    {"key": "haircare", "title": "Укладка", "description": "Уложить волосы, 1 минута.", "frequency": "daily_morning"}
  ]
}`

var (
	testHabitKeys = []string{"skincare_am", "skincare_pm", "haircare", "wardrobe_reset"}
	testImageIDs  = []string{"img-hair-1", "img-skin-1", "img-ward-1"}
)

func testBlueprint() plans.Blueprint {
	return plans.Blueprint{HabitKeys: testHabitKeys}
}

func mustPlanContent(t *testing.T, content string) plans.PlanContent {
	t.Helper()
	var pc plans.PlanContent
	if err := json.Unmarshal([]byte(content), &pc); err != nil {
		t.Fatalf("invalid fixture JSON: %v", err)
	}
	return pc
}

func marshalPlan(t *testing.T, pc plans.PlanContent) string {
	t.Helper()
	data, err := json.Marshal(pc)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	return string(data)
}

func TestParseAndValidatePlanValid(t *testing.T) {
	out, err := ParseAndValidatePlan(validPlanJSON, testBlueprint(), testImageIDs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Summary == "" || len(out.Habits) != 3 {
		t.Errorf("unexpected content: %+v", out)
	}
	if len(out.Haircut.ImageIDs) != 1 || out.Haircut.ImageIDs[0] != "img-hair-1" {
		t.Errorf("unexpected haircut image IDs: %v", out.Haircut.ImageIDs)
	}
}

func TestParseAndValidatePlanMarkdownFences(t *testing.T) {
	_, err := ParseAndValidatePlan("```json\n"+validPlanJSON+"\n```", testBlueprint(), testImageIDs)
	if err != nil {
		t.Fatalf("fenced JSON must be accepted: %v", err)
	}
}

func TestParseAndValidatePlanInvalidJSON(t *testing.T) {
	_, err := ParseAndValidatePlan("this is not json", testBlueprint(), testImageIDs)
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}

func TestParseAndValidatePlanTrailingData(t *testing.T) {
	_, err := ParseAndValidatePlan(validPlanJSON+"\n{\"extra\": true}", testBlueprint(), testImageIDs)
	if err == nil || !strings.Contains(err.Error(), "trailing data") {
		t.Fatalf("expected trailing data error, got: %v", err)
	}
}

func TestParseAndValidatePlanMissingTeaser(t *testing.T) {
	pc := mustPlanContent(t, validPlanJSON)
	pc.Skincare.Teaser = "  "
	_, err := ParseAndValidatePlan(marshalPlan(t, pc), testBlueprint(), testImageIDs)
	if err == nil || !strings.Contains(err.Error(), "skincare.teaser is empty") {
		t.Fatalf("expected empty teaser error, got: %v", err)
	}
}

func TestParseAndValidatePlanTooManyHabits(t *testing.T) {
	pc := mustPlanContent(t, validPlanJSON)
	pc.Habits = append(pc.Habits, plans.Habit{Key: "sleep", Title: "Сон", Description: "Спать 7-8 часов.", Frequency: "daily"})
	pc.Habits = append(pc.Habits, plans.Habit{Key: "water", Title: "Вода", Description: "1.5 литра воды.", Frequency: "daily"})
	pc.Habits = append(pc.Habits, plans.Habit{Key: "posture", Title: "Осанка", Description: "Контроль осанки.", Frequency: "daily"})
	bp := testBlueprint()
	bp.HabitKeys = append(bp.HabitKeys, "sleep", "water", "posture")
	_, err := ParseAndValidatePlan(marshalPlan(t, pc), bp, testImageIDs)
	if err == nil || !strings.Contains(err.Error(), "habits count is 6") {
		t.Fatalf("expected habits count error, got: %v", err)
	}
}

func TestParseAndValidatePlanUnknownHabitKey(t *testing.T) {
	pc := mustPlanContent(t, validPlanJSON)
	pc.Habits[0].Key = "unknown_key"
	_, err := ParseAndValidatePlan(marshalPlan(t, pc), testBlueprint(), testImageIDs)
	if err == nil || !strings.Contains(err.Error(), "not in the blueprint habit_keys") {
		t.Fatalf("expected unknown habit key error, got: %v", err)
	}
}

func TestParseAndValidatePlanForbiddenTerm(t *testing.T) {
	pc := mustPlanContent(t, validPlanJSON)
	pc.Haircut.Details = "Попробуй mewing для челюсти."
	_, err := ParseAndValidatePlan(marshalPlan(t, pc), testBlueprint(), testImageIDs)
	if err == nil || !strings.Contains(err.Error(), "forbidden content") {
		t.Fatalf("expected forbidden content error, got: %v", err)
	}
}

func TestParseAndValidatePlanNumericRating(t *testing.T) {
	pc := mustPlanContent(t, validPlanJSON)
	pc.Summary = "Твоя внешность улучшится с 4/10 до 7/10."
	_, err := ParseAndValidatePlan(marshalPlan(t, pc), testBlueprint(), testImageIDs)
	if err == nil || !strings.Contains(err.Error(), "forbidden content") {
		t.Fatalf("expected forbidden content error for numeric rating, got: %v", err)
	}
}

func TestParseAndValidatePlanDropsUnknownImageIDs(t *testing.T) {
	pc := mustPlanContent(t, validPlanJSON)
	pc.Wardrobe.ImageIDs = []string{"img-ward-1", "img-fake-1"}
	out, err := ParseAndValidatePlan(marshalPlan(t, pc), testBlueprint(), testImageIDs)
	if err != nil {
		t.Fatalf("unknown image IDs must not fail validation: %v", err)
	}
	if len(out.Wardrobe.ImageIDs) != 1 || out.Wardrobe.ImageIDs[0] != "img-ward-1" {
		t.Errorf("unknown image IDs not dropped: %v", out.Wardrobe.ImageIDs)
	}
}

func TestParseAndValidatePlanBlockedIngredient(t *testing.T) {
	pc := mustPlanContent(t, validPlanJSON)
	pc.Skincare.Details = "Вечером нанеси ретинол на чистую кожу."
	bp := testBlueprint()
	bp.Skincare.BlockedActives = []string{"Ретинол", "retinol", "третиноин"}
	_, err := ParseAndValidatePlan(marshalPlan(t, pc), bp, testImageIDs)
	if err == nil || !strings.Contains(err.Error(), `blocked active ingredient "ретинол"`) {
		t.Fatalf("expected blocked ingredient error, got: %v", err)
	}
}

func TestParseAndValidatePlanEmptySummary(t *testing.T) {
	pc := mustPlanContent(t, validPlanJSON)
	pc.Summary = ""
	_, err := ParseAndValidatePlan(marshalPlan(t, pc), testBlueprint(), testImageIDs)
	if err == nil || !strings.Contains(err.Error(), "summary is empty") {
		t.Fatalf("expected empty summary error, got: %v", err)
	}
}

func TestBlockedIngredientsAcrossPlanTexts(t *testing.T) {
	for _, field := range []string{"summary", "habits.title", "habits.description", "skincare", "haircut", "wardrobe"} {
		for _, text := range []string{"Нанеси ретинол", "Пока не используй ретинол", "Добавь салициловую кислоту", "Без салициловой кислоты"} {
			t.Run(field+"/"+text, func(t *testing.T) {
				pc := mustPlanContent(t, validPlanJSON)
				switch field {
				case "summary":
					pc.Summary = text
				case "habits.title":
					pc.Habits[1].Title = text
				case "habits.description":
					pc.Habits[1].Description = text
				case "skincare":
					pc.Skincare.Details = text
				case "haircut":
					pc.Haircut.Teaser = text
				case "wardrobe":
					pc.Wardrobe.Details = text
				}
				bp := testBlueprint()
				bp.Skincare.BlockedActives = []string{"ретинол", "салициловая кислота"}
				_, err := ParseAndValidatePlan(marshalPlan(t, pc), bp, testImageIDs)
				if err == nil || !strings.Contains(err.Error(), "blocked active ingredient") {
					t.Fatalf("expected blocked ingredient error, got %v", err)
				}
			})
		}
	}
}

func TestBlockedIngredientWholeWords(t *testing.T) {
	reasons := blockedIngredientReasons(map[string]string{"summary": "Безопасный уход с ниацинамидом и кремом."}, []string{"ретинол", "салициловая кислота", ""})
	if len(reasons) != 0 {
		t.Fatalf("unexpected reasons: %v", reasons)
	}
}

func TestBlockedIngredientCaseForms(t *testing.T) {
	cases := map[string]string{
		"салициловая кислота": "средство с салициловой кислотой",
		"гликолевая кислота":  "используйте гликолевую кислоту",
		"молочная кислота":    "пилинг с молочной кислотой",
		"ретиноиды":           "избегайте ретиноидов",
		"ретинол":             "крем с ретинолом",
		"азелаиновая кислота": "азелаиновую кислоту вечером",
	}
	for blocked, text := range cases {
		if r := blockedIngredientReasons(map[string]string{"details": text}, []string{blocked}); len(r) == 0 {
			t.Errorf("%q not detected in %q", blocked, text)
		}
	}
	// Other acids are not the blocked one.
	if r := blockedIngredientReasons(map[string]string{"details": "гиалуроновая кислота и азелаиновой кислотой"},
		[]string{"салициловая кислота"}); len(r) != 0 {
		t.Errorf("false positive: %v", r)
	}
}
