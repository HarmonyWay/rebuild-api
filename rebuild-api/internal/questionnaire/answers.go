package questionnaire

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Answers is one completed questionnaire. JSON names match the question keys.
// Booleans are pointers so that "not answered" differs from "no".
type Answers struct {
	Gender            string   `json:"gender"`
	AgeRange          string   `json:"age_range"`
	Goals             []string `json:"goals"`
	FaceShape         string   `json:"face_shape"`
	HairLength        string   `json:"hair_length"`
	HairTexture       string   `json:"hair_texture"`
	HairDensity       string   `json:"hair_density"`
	StylingTime       string   `json:"styling_time"`
	SkinType          string   `json:"skin_type"`
	SkinSensitive     *bool    `json:"skin_sensitive"`
	SkinConcerns      []string `json:"skin_concerns"`
	SkinConditions    []string `json:"skin_conditions"`
	PregnantOrNursing *bool    `json:"pregnant_or_nursing,omitempty"`
	StyleGoal         string   `json:"style_goal"`
	Climate           string   `json:"climate"`
	Budget            string   `json:"budget"`
}

// Field error codes; the frontend maps them to messages.
const (
	ErrRequired       = "required"
	ErrInvalidOption  = "invalid_option"
	ErrTooMany        = "too_many"
	ErrDuplicate      = "duplicate"
	ErrNoneWithOthers = "none_with_others"
)

// ValidationError maps question keys to field error codes.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + ": " + e.Fields[k]
	}
	return "invalid answers: " + strings.Join(parts, ", ")
}

// field gives generic access to one answer, so validation can walk Schema.
type field struct {
	single *string
	multi  *[]string
	flag   **bool
}

func (a *Answers) fields() map[string]field {
	return map[string]field{
		KeyGender:            {single: &a.Gender},
		KeyAgeRange:          {single: &a.AgeRange},
		KeyGoals:             {multi: &a.Goals},
		KeyFaceShape:         {single: &a.FaceShape},
		KeyHairLength:        {single: &a.HairLength},
		KeyHairTexture:       {single: &a.HairTexture},
		KeyHairDensity:       {single: &a.HairDensity},
		KeyStylingTime:       {single: &a.StylingTime},
		KeySkinType:          {single: &a.SkinType},
		KeySkinSensitive:     {flag: &a.SkinSensitive},
		KeySkinConcerns:      {multi: &a.SkinConcerns},
		KeySkinConditions:    {multi: &a.SkinConditions},
		KeyPregnantOrNursing: {flag: &a.PregnantOrNursing},
		KeyStyleGoal:         {single: &a.StyleGoal},
		KeyClimate:           {single: &a.Climate},
		KeyBudget:            {single: &a.Budget},
	}
}

// Validate checks every visible question is answered with allowed options.
// Answers to hidden questions (e.g. pregnancy for men) are cleared, not
// rejected, so the frontend may send a default value for them.
func (a *Answers) Validate() error {
	fields := a.fields()
	if len(fields) != len(Schema) {
		panic(fmt.Sprintf("questionnaire: %d answer fields for %d questions", len(fields), len(Schema)))
	}
	errs := map[string]string{}
	for _, q := range Schema {
		f, ok := fields[q.Key]
		if !ok {
			panic("questionnaire: no answer field for question " + q.Key)
		}
		if q.ShowIf != nil {
			cond := fields[q.ShowIf.Key]
			if cond.single == nil || *cond.single != q.ShowIf.Equals {
				f.clear()
				continue
			}
		}
		if code := q.check(f); code != "" {
			errs[q.Key] = code
		}
	}
	if len(errs) > 0 {
		return &ValidationError{Fields: errs}
	}
	return nil
}

func (f field) clear() {
	switch {
	case f.single != nil:
		*f.single = ""
	case f.multi != nil:
		*f.multi = nil
	case f.flag != nil:
		*f.flag = nil
	}
}

func (q Question) check(f field) string {
	switch q.Type {
	case Boolean:
		if *f.flag == nil {
			return ErrRequired
		}
	case Single:
		if *f.single == "" {
			return ErrRequired
		}
		if !q.allows(*f.single) {
			return ErrInvalidOption
		}
	case Multi:
		values := *f.multi
		if len(values) == 0 {
			return ErrRequired
		}
		for i, v := range values {
			if !q.allows(v) {
				return ErrInvalidOption
			}
			if slices.Contains(values[:i], v) {
				return ErrDuplicate
			}
		}
		if len(values) > 1 && slices.Contains(values, None) {
			return ErrNoneWithOthers
		}
		if q.MaxSelected > 0 && len(values) > q.MaxSelected {
			return ErrTooMany
		}
	}
	return ""
}

func (q Question) allows(value string) bool {
	for _, o := range q.Options {
		if o.Value == value {
			return true
		}
	}
	return false
}

// Has reports whether a multi answer contains value.
func Has(values []string, value string) bool { return slices.Contains(values, value) }

// IsTrue reports whether a boolean answer is yes.
func IsTrue(b *bool) bool { return b != nil && *b }
