package plans

import (
	"slices"
	"strings"
	"testing"

	q "github.com/HarmonyWay/rebuild-api/internal/questionnaire"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire/qtest"
)

func options(key string) []string {
	for _, question := range q.Schema {
		if question.Key == key {
			var values []string
			for _, o := range question.Options {
				values = append(values, o.Value)
			}
			return values
		}
	}
	panic("no question " + key)
}

// familyOf finds the family of an allowed active by its name.
func familyOf(t *testing.T, name string) string {
	t.Helper()
	for _, list := range [][]active{gentleActives} {
		for _, a := range list {
			if a.Name == name {
				return a.Family
			}
		}
	}
	for _, m := range []map[string][]active{concernActives, skinTypeActives} {
		for _, list := range m {
			for _, a := range list {
				if a.Name == name {
					return a.Family
				}
			}
		}
	}
	t.Fatalf("unknown active %q", name)
	return ""
}

func blocks(bp Blueprint, family string) bool {
	return slices.Contains(bp.Skincare.BlockedActives, familyNames[family][0])
}

func TestSkincareSafety(t *testing.T) {
	tests := []struct {
		name           string
		change         func(*q.Answers)
		mustBlock      []string
		dermatologist  bool
		wantAllowedAny bool
	}{
		{
			name: "pregnancy blocks retinoids and salicylic acid",
			change: func(a *q.Answers) {
				a.Gender, a.PregnantOrNursing = "female", qtest.Bool(true)
				a.SkinConcerns = []string{"acne", "aging"}
			},
			mustBlock: []string{famRetinoid, famBHA}, wantAllowedAny: true,
		},
		{
			name: "sensitive skin blocks acids, retinoids and vitamin C",
			change: func(a *q.Answers) {
				a.SkinSensitive = qtest.Bool(true)
				a.SkinConcerns = []string{"blackheads", "dark_spots", "aging"}
			},
			mustBlock: []string{famRetinoid, famBHA, famAHA, famVitaminC}, wantAllowedAny: true,
		},
		{
			name: "medical condition sends to a dermatologist with gentle care only",
			change: func(a *q.Answers) {
				a.SkinConditions = []string{"rosacea"}
				a.SkinConcerns = []string{"redness", "acne"}
			},
			mustBlock:     []string{famRetinoid, famBHA, famAHA, famVitaminC, famAzelaic},
			dermatologist: true, wantAllowedAny: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := qtest.Valid()
			tt.change(&a)
			if err := a.Validate(); err != nil {
				t.Fatal(err)
			}
			bp := BuildBlueprint(a)
			for _, family := range tt.mustBlock {
				if !blocks(bp, family) {
					t.Errorf("%s is not blocked: %v", family, bp.Skincare.BlockedActives)
				}
				for _, name := range bp.Skincare.AllowedActives {
					if familyOf(t, name) == family {
						t.Errorf("blocked %s is allowed as %q", family, name)
					}
				}
			}
			if bp.Skincare.NeedsDermatologist != tt.dermatologist {
				t.Errorf("NeedsDermatologist = %v", bp.Skincare.NeedsDermatologist)
			}
			if tt.wantAllowedAny && len(bp.Skincare.AllowedActives) == 0 {
				t.Error("no allowed actives: gentle care expected")
			}
		})
	}
}

func TestNoBlocksWithoutReason(t *testing.T) {
	a := qtest.Valid()
	a.SkinConcerns = []string{"acne", "aging"}
	bp := BuildBlueprint(a)
	if len(bp.Skincare.BlockedActives) != 0 || bp.Skincare.NeedsDermatologist {
		t.Fatalf("unexpected restrictions: %+v", bp.Skincare)
	}
	want := []string{"салициловая кислота 2%", "азелаиновая кислота 10%"}
	if !slices.Equal(bp.Skincare.AllowedActives, want) {
		t.Fatalf("AllowedActives = %v, want %v", bp.Skincare.AllowedActives, want)
	}
}

func TestBlueprintLabelsAndHabits(t *testing.T) {
	a := qtest.Valid()
	a.HairTexture = "curly"
	bp := BuildBlueprint(a)
	if bp.Profile.Gender != "Мужчина" || bp.Wardrobe.Climate != "Умеренный" || bp.Profile.BudgetRUB != 15000 {
		t.Errorf("profile not labelled: %+v", bp.Profile)
	}
	if !strings.Contains(bp.Haircut.Directions[0], "кудряв") {
		t.Errorf("curly hair must get a curly cut first: %v", bp.Haircut.Directions)
	}
	want := []string{HabitSkincareAM, HabitSkincarePM, HabitSPF, HabitHairStyling, HabitOutfitPrep}
	if !slices.Equal(bp.HabitKeys, want) {
		t.Errorf("HabitKeys = %v, want %v", bp.HabitKeys, want)
	}

	a.StylingTime, a.Goals = "none", []string{"dating"}
	if got := BuildBlueprint(a).HabitKeys; slices.Contains(got, HabitHairStyling) || slices.Contains(got, HabitOutfitPrep) {
		t.Errorf("HabitKeys = %v: no styling or outfit habits expected", got)
	}
}

// TestEveryAnswerCombination guards the tables: any valid questionnaire must
// produce a complete blueprint.
func TestEveryAnswerCombination(t *testing.T) {
	for _, gender := range options(q.KeyGender) {
		for _, face := range options(q.KeyFaceShape) {
			for _, texture := range options(q.KeyHairTexture) {
				for _, style := range options(q.KeyStyleGoal) {
					for _, climate := range options(q.KeyClimate) {
						a := qtest.Valid()
						a.Gender, a.FaceShape, a.HairTexture, a.StyleGoal, a.Climate = gender, face, texture, style, climate
						a.PregnantOrNursing = qtest.Bool(false)
						if err := a.Validate(); err != nil {
							t.Fatal(err)
						}
						bp := BuildBlueprint(a)
						if n := len(bp.Haircut.Directions); n < 2 {
							t.Fatalf("%s/%s/%s: %d haircut directions", gender, face, texture, n)
						}
						if n := len(bp.Wardrobe.CapsuleItems); n < 5 || n > 7 {
							t.Fatalf("%s/%s/%s: %d capsule items", gender, style, climate, n)
						}
						if len(bp.Wardrobe.Palette) == 0 || len(bp.HabitKeys) != maxHabitKeys {
							t.Fatalf("%s/%s: incomplete blueprint %+v", gender, style, bp)
						}
					}
				}
			}
		}
	}
	for _, concern := range options(q.KeySkinConcerns) {
		if concern != q.None && len(concernActives[concern]) == 0 {
			t.Errorf("no actives for concern %s", concern)
		}
	}
	for _, budget := range options(q.KeyBudget) {
		if budgetRUB[budget] == 0 {
			t.Errorf("no amount for budget %s", budget)
		}
	}
}
