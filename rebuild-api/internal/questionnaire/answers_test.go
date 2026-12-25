package questionnaire_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	q "github.com/HarmonyWay/rebuild-api/internal/questionnaire"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire/qtest"
)

func TestValidAnswers(t *testing.T) {
	a := qtest.Valid()
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	var fromJSON q.Answers
	if err := json.Unmarshal([]byte(qtest.JSON), &fromJSON); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fromJSON, qtest.Valid()) {
		t.Fatalf("qtest.JSON and qtest.Valid() differ:\n%+v\n%+v", fromJSON, qtest.Valid())
	}
}

func TestInvalidAnswers(t *testing.T) {
	tests := []struct {
		name   string
		change func(*q.Answers)
		key    string
		code   string
	}{
		{"missing single", func(a *q.Answers) { a.FaceShape = "" }, q.KeyFaceShape, q.ErrRequired},
		{"unknown option", func(a *q.Answers) { a.Gender = "robot" }, q.KeyGender, q.ErrInvalidOption},
		{"missing multi", func(a *q.Answers) { a.Goals = nil }, q.KeyGoals, q.ErrRequired},
		{"too many goals", func(a *q.Answers) { a.Goals = []string{"neat_look", "dating", "new_style", "self_care"} }, q.KeyGoals, q.ErrTooMany},
		{"duplicate option", func(a *q.Answers) { a.Goals = []string{"dating", "dating"} }, q.KeyGoals, q.ErrDuplicate},
		{"none with others", func(a *q.Answers) { a.SkinConcerns = []string{"none", "acne"} }, q.KeySkinConcerns, q.ErrNoneWithOthers},
		{"unknown multi option", func(a *q.Answers) { a.SkinConditions = []string{"flu"} }, q.KeySkinConditions, q.ErrInvalidOption},
		{"missing boolean", func(a *q.Answers) { a.SkinSensitive = nil }, q.KeySkinSensitive, q.ErrRequired},
		{"pregnancy unanswered for a woman", func(a *q.Answers) { a.Gender = "female" }, q.KeyPregnantOrNursing, q.ErrRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := qtest.Valid()
			tt.change(&a)
			var verr *q.ValidationError
			if err := a.Validate(); !errors.As(err, &verr) || verr.Fields[tt.key] != tt.code || len(verr.Fields) != 1 {
				t.Fatalf("Validate() = %v, want only %s: %s", err, tt.key, tt.code)
			}
		})
	}
}

func TestHiddenQuestionIsCleared(t *testing.T) {
	a := qtest.Valid() // a man
	a.PregnantOrNursing = qtest.Bool(true)
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	if a.PregnantOrNursing != nil {
		t.Fatal("pregnancy answer of a man must be cleared")
	}

	a = qtest.Valid()
	a.Gender = "female"
	a.PregnantOrNursing = qtest.Bool(false)
	if err := a.Validate(); err != nil || a.PregnantOrNursing == nil {
		t.Fatalf("Validate() = %v, answer = %v; want the answer kept", err, a.PregnantOrNursing)
	}
}

func TestSchemaIsConsistent(t *testing.T) {
	seen := map[string]bool{}
	for _, question := range q.Schema {
		if seen[question.Key] {
			t.Errorf("duplicate question %s", question.Key)
		}
		seen[question.Key] = true
		if (question.Type == q.Boolean) != (len(question.Options) == 0) {
			t.Errorf("%s: only boolean questions have no options", question.Key)
		}
		if question.ShowIf != nil && !seen[question.ShowIf.Key] {
			t.Errorf("%s depends on %s, which must come earlier", question.Key, question.ShowIf.Key)
		}
	}
	// Validate panics if Answers and Schema disagree.
	a := qtest.Valid()
	_ = a.Validate()
}
