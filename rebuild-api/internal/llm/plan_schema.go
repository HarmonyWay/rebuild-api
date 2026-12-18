package llm

// planJSONSchema is embedded in the user prompt so the model returns exactly
// the structure the Go validator and frontend expect.
const planJSONSchema = `{
  "type": "object",
  "required": ["summary", "haircut", "skincare", "wardrobe", "habits"],
  "properties": {
    "summary": {
      "type": "string",
      "description": "2-4 предложения: персональный вывод о профиле пользователя на русском"
    },
    "haircut": { "$ref": "#/$defs/section" },
    "skincare": { "$ref": "#/$defs/section" },
    "wardrobe": { "$ref": "#/$defs/section" },
    "habits": {
      "type": "array",
      "minItems": 3,
      "maxItems": 5,
      "items": {
        "type": "object",
        "required": ["key", "title", "description", "frequency"],
        "properties": {
          "key": {
            "type": "string",
            "description": "ровно одно значение из списка habit_keys blueprint"
          },
          "title": { "type": "string" },
          "description": { "type": "string" },
          "frequency": {
            "type": "string",
            "description": "например: daily_morning, daily_evening, weekly"
          }
        }
      }
    }
  },
  "$defs": {
    "section": {
      "type": "object",
      "required": ["teaser", "details"],
      "properties": {
        "teaser": {
          "type": "string",
          "description": "одна конкретная бесплатная рекомендация на русском (видна до оплаты)"
        },
        "details": {
          "type": "string",
          "description": "полная пошаговая платная инструкция на русском (после оплаты)"
        },
        "image_ids": {
          "type": "array",
          "items": { "type": "string" },
          "description": "только ID из списка allowed_catalog_image_ids; пустой массив, если ничего не подходит"
        }
      }
    }
  }
}`
