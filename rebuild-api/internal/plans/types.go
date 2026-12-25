package plans

// Blueprint is the deterministic, rule-based input for LLM plan generation.
// It is produced by the plans rules engine from questionnaire answers.
type Blueprint struct {
	Profile   Profile           `json:"profile"`
	Haircut   HaircutBlueprint  `json:"haircut"`
	Skincare  SkincareBlueprint `json:"skincare"`
	Wardrobe  WardrobeBlueprint `json:"wardrobe"`
	HabitKeys []string          `json:"habit_keys"`
}

// Profile contains the user's high-level goals and constraints.
type Profile struct {
	Gender            string   `json:"gender,omitempty"`
	AgeRange          string   `json:"age_range,omitempty"`
	Goals             []string `json:"goals,omitempty"`
	StyleGoal         string   `json:"style_goal,omitempty"`
	Climate           string   `json:"climate,omitempty"`
	BudgetRUB         int      `json:"budget_rub,omitempty"`
	PregnantOrNursing bool     `json:"pregnant_or_nursing,omitempty"`
}

// HaircutBlueprint constrains haircut recommendations.
type HaircutBlueprint struct {
	FaceShape   string   `json:"face_shape,omitempty"`
	HairLength  string   `json:"hair_length,omitempty"`
	HairTexture string   `json:"hair_texture,omitempty"`
	HairDensity string   `json:"hair_density,omitempty"`
	Maintenance string   `json:"maintenance,omitempty"`
	Directions  []string `json:"directions"`
	BarberNotes []string `json:"barber_notes,omitempty"`
}

// SkincareBlueprint constrains skincare recommendations and encodes safety rules.
type SkincareBlueprint struct {
	SkinType           string   `json:"skin_type,omitempty"`
	Concerns           []string `json:"concerns,omitempty"`
	AllowedActives     []string `json:"allowed_actives"`
	BlockedActives     []string `json:"blocked_actives"`
	NeedsDermatologist bool     `json:"needs_dermatologist,omitempty"`
}

// WardrobeBlueprint constrains capsule wardrobe recommendations.
type WardrobeBlueprint struct {
	StyleGoal    string   `json:"style_goal,omitempty"`
	Climate      string   `json:"climate,omitempty"`
	BudgetRUB    int      `json:"budget_rub,omitempty"`
	CapsuleItems []string `json:"capsule_items"`
	Palette      []string `json:"palette,omitempty"`
}

// PlanContent is the structured plan produced by the LLM.
// Teaser fields belong to the free plan, details fields to the paid plan.
type PlanContent struct {
	Summary  string  `json:"summary"`
	Haircut  Section `json:"haircut"`
	Skincare Section `json:"skincare"`
	Wardrobe Section `json:"wardrobe"`
	Habits   []Habit `json:"habits"`
}

// Section is one plan area (haircut, skincare, or wardrobe).
type Section struct {
	Teaser   string   `json:"teaser"`
	Details  string   `json:"details"`
	ImageIDs []string `json:"image_ids,omitempty"`
}

// Habit is a single trackable action from the paid 4-week habit plan.
type Habit struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Frequency   string `json:"frequency"`
}
