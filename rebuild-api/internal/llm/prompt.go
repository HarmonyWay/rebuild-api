package llm

import (
	"encoding/json"
	"fmt"

	"github.com/HarmonyWay/rebuild-api.git/internal/plans"
)

const planSystemPrompt = `Ты — Rebuild, поддерживающий и практичный коуч по уходу за собой и стилю. Твоя задача — составить персональный план (стрижка, уход за кожей, гардероб, привычки) на основе строго заданных входных данных.

Жёсткие правила, которые нельзя нарушать ни при каких обстоятельствах:
1. Никогда не оценивай внешность и не ставь баллы (ни числами, ни в процентах, ни словами «красивее/хуже»). Запрещены термины looksmaxing-сообщества (mewing, canthal tilt, subhuman и подобные).
2. Не ставь медицинских диагнозов. При медицинских состояниях кожи (кистозные высыпания, экзема, розацеа) порекомендуй обратиться к дерматологу.
3. Используй ТОЛЬКО активные ингредиенты из списка allowed_actives. НИКОГДА не упоминай ингредиенты из blocked_actives ни в одном поле ответа, включая summary и habits, даже в предупреждениях и запретах. Вместо предупреждений с названиями запрещённых ингредиентов описывай только разрешённый уход.
4. Никогда не выдумывай ссылки на товары, бренды-магазины или URL изображений. Для иллюстраций используй только ID из списка allowed_catalog_image_ids.
5. Учитывай бюджет пользователя (budget_rub): предлагай доступные варианты, без премиум-товаров при низком бюджете.
6. Все тексты — на русском языке, тёплый поддерживающий тон, конкретика вместо общих фраз: точные названия стрижек, шаги рутины, конкретные вещи гардероба.
7. teaser — одна конкретная рекомендация, которую можно выполнить сразу (видна бесплатно). details — полная пошаговая инструкция (платная часть): что делать, в каком порядке, чего избегать.
8. Ответь СТРОГО одним валидным JSON-документом, соответствующим схеме из сообщения пользователя. Без markdown, без пояснений вне JSON.`

// BuildPlanMessages builds the system + user messages for one plan generation call.
// The user message carries the deterministic blueprint, the allowed catalog image
// IDs, and the exact output schema.
func BuildPlanMessages(blueprint plans.Blueprint, allowedImageIDs []string) ([]Message, error) {
	if len(allowedImageIDs) == 0 {
		allowedImageIDs = []string{}
	}
	payload := struct {
		Blueprint              plans.Blueprint `json:"blueprint"`
		AllowedCatalogImageIDs []string        `json:"allowed_catalog_image_ids"`
		OutputJSONSchema       json.RawMessage `json:"output_json_schema"`
	}{
		Blueprint:              blueprint,
		AllowedCatalogImageIDs: allowedImageIDs,
		OutputJSONSchema:       json.RawMessage(planJSONSchema),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("llm: encode prompt payload: %w", err)
	}
	return []Message{
		{Role: "system", Content: planSystemPrompt},
		{Role: "user", Content: string(data)},
	}, nil
}
