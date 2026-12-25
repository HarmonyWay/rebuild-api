package plans

import (
	"slices"

	q "github.com/HarmonyWay/rebuild-api/internal/questionnaire"
)

// BuildBlueprint turns validated answers into the deterministic input of plan
// generation. Safety rules are applied here, in code, so they hold whatever
// the LLM does; the LLM validator then rejects any blocked ingredient.
func BuildBlueprint(a q.Answers) Blueprint {
	return Blueprint{
		Profile: Profile{
			Gender:            q.Label(q.KeyGender, a.Gender),
			AgeRange:          q.Label(q.KeyAgeRange, a.AgeRange),
			Goals:             q.Labels(q.KeyGoals, a.Goals),
			StyleGoal:         q.Label(q.KeyStyleGoal, a.StyleGoal),
			Climate:           q.Label(q.KeyClimate, a.Climate),
			BudgetRUB:         budgetRUB[a.Budget],
			PregnantOrNursing: q.IsTrue(a.PregnantOrNursing),
		},
		Haircut:   buildHaircut(a),
		Skincare:  buildSkincare(a),
		Wardrobe:  buildWardrobe(a),
		HabitKeys: buildHabitKeys(a),
	}
}

func buildHaircut(a q.Answers) HaircutBlueprint {
	directions := slices.Clone(haircutDirections[a.Gender][a.FaceShape])
	if d, ok := textureDirections[a.Gender][a.HairTexture]; ok {
		directions[0] = d
	}

	var notes []string
	for _, n := range []string{
		textureNotes[a.HairTexture],
		densityNotes[a.HairDensity],
		stylingNotes[a.StylingTime],
		lengthNotes[a.HairLength],
	} {
		if n != "" {
			notes = append(notes, n)
		}
	}

	return HaircutBlueprint{
		FaceShape:   q.Label(q.KeyFaceShape, a.FaceShape),
		HairLength:  q.Label(q.KeyHairLength, a.HairLength),
		HairTexture: q.Label(q.KeyHairTexture, a.HairTexture),
		HairDensity: q.Label(q.KeyHairDensity, a.HairDensity),
		Maintenance: q.Label(q.KeyStylingTime, a.StylingTime),
		Directions:  directions,
		BarberNotes: notes,
	}
}

func buildSkincare(a q.Answers) SkincareBlueprint {
	conditions := withoutNone(a.SkinConditions)
	concerns := withoutNone(a.SkinConcerns)

	blocked := map[string]bool{}
	block := func(families []string) {
		for _, f := range families {
			blocked[f] = true
		}
	}
	if q.IsTrue(a.PregnantOrNursing) {
		block(pregnancyBlocked)
	}
	if q.IsTrue(a.SkinSensitive) {
		block(sensitiveBlocked)
	}
	if len(conditions) > 0 {
		block(conditionBlocked)
	}

	// Candidates in priority order: per concern, or per skin type if none.
	var candidates []active
	for _, c := range concerns {
		candidates = append(candidates, concernActives[c]...)
	}
	if len(concerns) == 0 {
		candidates = skinTypeActives[a.SkinType]
	}

	allowed := pickActives(candidates, blocked)
	// Everything the user needed was blocked: offer gentle care instead of nothing.
	if len(allowed) == 0 && len(candidates) > 0 {
		allowed = pickActives(gentleActives, blocked)
	}

	blockedNames := []string{}
	for _, family := range []string{famRetinoid, famBHA, famAHA, famVitaminC, famAzelaic} {
		if blocked[family] {
			blockedNames = append(blockedNames, familyNames[family]...)
		}
	}

	return SkincareBlueprint{
		SkinType:           q.Label(q.KeySkinType, a.SkinType),
		Concerns:           q.Labels(q.KeySkinConcerns, concerns),
		AllowedActives:     allowed,
		BlockedActives:     blockedNames,
		NeedsDermatologist: len(conditions) > 0,
	}
}

// pickActives takes up to maxActives names, skipping blocked families and
// repeating no family.
func pickActives(candidates []active, blocked map[string]bool) []string {
	names := []string{}
	used := map[string]bool{}
	for _, c := range candidates {
		if len(names) == maxActives {
			break
		}
		if blocked[c.Family] || used[c.Family] {
			continue
		}
		used[c.Family] = true
		names = append(names, c.Name)
	}
	return names
}

func buildWardrobe(a q.Answers) WardrobeBlueprint {
	items := slices.Clone(capsuleItems[a.Gender][a.StyleGoal])
	if item, ok := climateItems[a.Climate]; ok {
		items = append(items, item)
	}
	return WardrobeBlueprint{
		StyleGoal:    q.Label(q.KeyStyleGoal, a.StyleGoal),
		Climate:      q.Label(q.KeyClimate, a.Climate),
		BudgetRUB:    budgetRUB[a.Budget],
		CapsuleItems: items,
		Palette:      slices.Clone(stylePalettes[a.StyleGoal]),
	}
}

func buildHabitKeys(a q.Answers) []string {
	keys := []string{HabitSkincareAM, HabitSkincarePM, HabitSPF}
	if a.StylingTime != "none" && a.HairLength != "buzz" {
		keys = append(keys, HabitHairStyling)
	}
	if q.Has(a.Goals, "work_image") || q.Has(a.Goals, "new_style") {
		keys = append(keys, HabitOutfitPrep)
	}
	keys = append(keys, HabitWater, HabitSleep)
	return keys[:maxHabitKeys]
}

func withoutNone(values []string) []string {
	out := []string{}
	for _, v := range values {
		if v != q.None {
			out = append(out, v)
		}
	}
	return out
}
