package llm

import (
	"strings"
	"testing"

	"github.com/HarmonyWay/rebuild-api.git/internal/plans"
)

func TestBuildPlanMessages(t *testing.T) {
	blueprint := plans.Blueprint{
		Profile: plans.Profile{Goals: []string{"выглядеть аккуратнее"}, BudgetRUB: 15000},
		Haircut: plans.HaircutBlueprint{
			FaceShape: "oval", HairTexture: "straight",
			Directions: []string{"кроп с текстурой"},
		},
		Skincare: plans.SkincareBlueprint{
			SkinType:       "combination",
			AllowedActives: []string{"ниацинамид"},
			BlockedActives: []string{"ретинол"},
		},
		Wardrobe:  plans.WardrobeBlueprint{CapsuleItems: []string{"белая футболка"}},
		HabitKeys: []string{"skincare_am"},
	}
	allowed := []string{"img-hair-1", "img-ward-1"}

	msgs, err := BuildPlanMessages(blueprint, allowed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected system+user messages, got %d", len(msgs))
	}
	if msgs[0].Role != "system" || msgs[1].Role != "user" {
		t.Errorf("unexpected roles: %q, %q", msgs[0].Role, msgs[1].Role)
	}

	sys := msgs[0].Content
	for _, want := range []string{"Rebuild", "JSON", "внешность", "диагнозов"} {
		if !strings.Contains(sys, want) {
			t.Errorf("system prompt missing %q", want)
		}
	}

	user := msgs[1].Content
	for _, want := range []string{"кроп с текстурой", "img-hair-1", "output_json_schema", "habit_keys", "ниацинамид"} {
		if !strings.Contains(user, want) {
			t.Errorf("user prompt missing %q", want)
		}
	}
}

func TestBuildPlanMessagesEmptyImageIDs(t *testing.T) {
	msgs, err := BuildPlanMessages(plans.Blueprint{HabitKeys: []string{"skincare_am"}}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(msgs[1].Content, `"allowed_catalog_image_ids":[]`) {
		t.Error("nil image IDs must serialize as empty array")
	}
}
