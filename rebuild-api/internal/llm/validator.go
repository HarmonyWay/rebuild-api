package llm

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/HarmonyWay/rebuild-api/internal/plans"
)

const (
	maxSummaryRunes = 2000
	maxTeaserRunes  = 1000
	maxDetailsRunes = 6000
	minHabits       = 3
	maxHabits       = 5
)

var forbiddenPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)looks?max`),
	regexp.MustCompile(`(?i)mewing`),
	regexp.MustCompile(`(?i)canthal`),
	regexp.MustCompile(`(?i)subhuman`),
	regexp.MustCompile(`(?i)\b\d{1,2}\s*/\s*10\b`),
	regexp.MustCompile(`(?i)оценк[а-я]*\s+внешности`),
	regexp.MustCompile(`(?i)балл(ов|а|ы)?\s+за\s+внешность`),
}

// ParseAndValidatePlan decodes the model's JSON output and enforces structure,
// habit-key, ingredient-safety, image-ID, length, and content-safety rules from
// the blueprint. Unknown image IDs are dropped; everything else invalid returns
// a ValidationError.
func ParseAndValidatePlan(content string, blueprint plans.Blueprint, allowedImageIDs []string) (plans.PlanContent, error) {
	var out plans.PlanContent

	dec := json.NewDecoder(strings.NewReader(normalizeJSONContent(content)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return out, &ValidationError{Reasons: []string{fmt.Sprintf("content is not valid plan JSON: %v", err)}}
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return out, &ValidationError{Reasons: []string{"content contains trailing data after the JSON document"}}
	}

	var reasons []string
	texts := map[string]string{"summary": out.Summary}
	sections := map[string]plans.Section{
		"haircut":  out.Haircut,
		"skincare": out.Skincare,
		"wardrobe": out.Wardrobe,
	}

	if strings.TrimSpace(out.Summary) == "" {
		reasons = append(reasons, "summary is empty")
	} else if n := utf8.RuneCountInString(out.Summary); n > maxSummaryRunes {
		reasons = append(reasons, fmt.Sprintf("summary exceeds %d characters (%d)", maxSummaryRunes, n))
	}

	for name, sec := range sections {
		if strings.TrimSpace(sec.Teaser) == "" {
			reasons = append(reasons, name+".teaser is empty")
		} else if n := utf8.RuneCountInString(sec.Teaser); n > maxTeaserRunes {
			reasons = append(reasons, fmt.Sprintf("%s.teaser exceeds %d characters (%d)", name, maxTeaserRunes, n))
		}
		if strings.TrimSpace(sec.Details) == "" {
			reasons = append(reasons, name+".details is empty")
		} else if n := utf8.RuneCountInString(sec.Details); n > maxDetailsRunes {
			reasons = append(reasons, fmt.Sprintf("%s.details exceeds %d characters (%d)", name, maxDetailsRunes, n))
		}
		texts[name+".teaser"] = sec.Teaser
		texts[name+".details"] = sec.Details
	}

	if n := len(out.Habits); n < minHabits || n > maxHabits {
		reasons = append(reasons, fmt.Sprintf("habits count is %d, expected between %d and %d", n, minHabits, maxHabits))
	}
	allowedKeys := make(map[string]bool, len(blueprint.HabitKeys))
	for _, k := range blueprint.HabitKeys {
		allowedKeys[k] = true
	}
	seen := make(map[string]bool, len(out.Habits))
	for i, h := range out.Habits {
		label := fmt.Sprintf("habits[%d]", i)
		if h.Key == "" {
			reasons = append(reasons, label+".key is empty")
		} else {
			if seen[h.Key] {
				reasons = append(reasons, label+".key duplicates key "+h.Key)
			}
			seen[h.Key] = true
			if len(allowedKeys) > 0 && !allowedKeys[h.Key] {
				reasons = append(reasons, label+".key "+h.Key+" is not in the blueprint habit_keys")
			}
		}
		if strings.TrimSpace(h.Title) == "" {
			reasons = append(reasons, label+".title is empty")
		}
		if strings.TrimSpace(h.Description) == "" {
			reasons = append(reasons, label+".description is empty")
		}
		if strings.TrimSpace(h.Frequency) == "" {
			reasons = append(reasons, label+".frequency is empty")
		}
		texts[label+".title"] = h.Title
		texts[label+".description"] = h.Description
	}

	for _, reason := range blockedIngredientReasons(texts, blueprint.Skincare.BlockedActives) {
		reasons = append(reasons, reason)
	}

	for field, text := range texts {
		for _, pattern := range forbiddenPatterns {
			if pattern.MatchString(text) {
				reasons = append(reasons, fmt.Sprintf("%s contains forbidden content", field))
				break
			}
		}
	}

	out.Haircut.ImageIDs = filterAllowedIDs(out.Haircut.ImageIDs, allowedImageIDs)
	out.Skincare.ImageIDs = filterAllowedIDs(out.Skincare.ImageIDs, allowedImageIDs)
	out.Wardrobe.ImageIDs = filterAllowedIDs(out.Wardrobe.ImageIDs, allowedImageIDs)

	if len(reasons) > 0 {
		return out, &ValidationError{Reasons: reasons}
	}
	return out, nil
}

func blockedIngredientReasons(texts map[string]string, blocked []string) []string {
	if len(blocked) == 0 {
		return nil
	}
	var reasons []string
	for _, b := range blocked {
		b = strings.ToLower(strings.TrimSpace(b))
		if b == "" {
			continue
		}
		needle := ingredientWords(b)
		for field, text := range texts {
			words := ingredientWords(text)
			for i := 0; len(needle) > 0 && i+len(needle) <= len(words); i++ {
				if strings.Join(words[i:i+len(needle)], " ") == strings.Join(needle, " ") {
					reasons = append(reasons, fmt.Sprintf("%s mentions blocked active ingredient %q", field, b))
					break
				}
			}
		}
	}
	return reasons
}

// russianEndings are tried in order, so longer endings come first. They cover
// noun and adjective cases: "салициловой кислотой", "ретиноидов".
var russianEndings = []string{
	"овыми", "овому", "овая", "овую", "овой", "овое", "овые", "овых", "овым", "овом",
	"ыми", "ими", "ого", "его", "ому", "ему", "ами", "ями", "ой", "ей", "ая", "яя", "ую", "юю",
	"ое", "ее", "ые", "ие", "ых", "их", "ым", "им", "ый", "ий", "ов", "ев", "ом", "ем",
	"а", "я", "у", "ю", "ы", "и", "е",
}

// ingredientWords normalizes common Russian case endings, without attempting
// synonym or translation matching. Match whole tokens to avoid substring hits.
func ingredientWords(text string) []string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for i, word := range words {
		for _, ending := range russianEndings {
			stem := strings.TrimSuffix(word, ending)
			if stem != word && utf8.RuneCountInString(stem) >= 4 {
				words[i] = stem
				break
			}
		}
	}
	return words
}

func filterAllowedIDs(ids, allowed []string) []string {
	if len(ids) == 0 {
		return nil
	}
	set := make(map[string]bool, len(allowed))
	for _, id := range allowed {
		set[id] = true
	}
	kept := make([]string, 0, len(ids))
	for _, id := range ids {
		if set[id] {
			kept = append(kept, id)
		}
	}
	return kept
}

func normalizeJSONContent(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}
