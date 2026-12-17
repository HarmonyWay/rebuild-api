package llm

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/HarmonyWay/rebuild-api.git/internal/plans"
)

// TestKimiLive runs one real generation against the Moonshot API.
// It is skipped unless LLM_API_KEY and LLM_MODEL are set, and always skipped
// under -short. Never part of CI.
func TestKimiLive(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping live Moonshot test in short mode")
	}
	apiKey := os.Getenv("LLM_API_KEY")
	model := os.Getenv("LLM_MODEL")
	if apiKey == "" || model == "" {
		t.Skip("LLM_API_KEY and LLM_MODEL not set; skipping live Moonshot test")
	}
	baseURL := os.Getenv("LLM_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.moonshot.ai/v1"
	}

	client := NewOpenAICompatClient(baseURL, apiKey, model, 90*time.Second)
	gen := NewPlanGenerator(client, nil, model, 0.4, 4000, 1)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	res, err := gen.GeneratePlan(ctx, GenerateInput{
		Blueprint: plans.Blueprint{
			Profile: plans.Profile{
				Goals:     []string{"выглядеть аккуратнее на работе"},
				StyleGoal: "smart_casual",
				Climate:   "умеренный",
				BudgetRUB: 15000,
			},
			Haircut: plans.HaircutBlueprint{
				FaceShape:   "oval",
				HairTexture: "straight",
				HairDensity: "medium",
				Maintenance: "low",
				Directions:  []string{"кроп с текстурой", "классический бокс"},
			},
			Skincare: plans.SkincareBlueprint{
				SkinType:       "combination",
				Concerns:       []string{"черные точки"},
				AllowedActives: []string{"ниацинамид 5%", "гликолевая кислота 5%"},
				BlockedActives: []string{"ретинол"},
			},
			Wardrobe: plans.WardrobeBlueprint{
				StyleGoal:    "smart_casual",
				Climate:      "умеренный",
				BudgetRUB:    15000,
				CapsuleItems: []string{"белая футболка", "тёмные джинсы", "рубашка-овершот"},
				Palette:      []string{"чёрный", "белый", "оливковый"},
			},
			HabitKeys: []string{"skincare_am", "skincare_pm", "haircare", "wardrobe_reset", "sleep"},
		},
		AllowedImageIDs: []string{},
	})
	if err != nil {
		t.Fatalf("live generation failed: %v", err)
	}
	if res.Content.Summary == "" || res.Usage.PromptTokens == 0 {
		t.Fatalf("unexpected empty result: %+v", res)
	}
	t.Logf("model=%s attempts=%d prompt_tokens=%d completion_tokens=%d duration=%s",
		res.Model, res.Attempts, res.Usage.PromptTokens, res.Usage.CompletionTokens, res.Duration)
}
