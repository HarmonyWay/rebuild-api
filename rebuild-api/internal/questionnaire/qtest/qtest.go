// Package qtest provides questionnaire answers for tests.
package qtest

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/questionnaire"
)

// Valid returns a complete valid questionnaire; tests change what they need.
func Valid() questionnaire.Answers {
	no := false
	return questionnaire.Answers{
		Gender:         "male",
		AgeRange:       "25_34",
		Goals:          []string{"neat_look", "work_image"},
		FaceShape:      "oval",
		HairLength:     "short",
		HairTexture:    "straight",
		HairDensity:    "medium",
		StylingTime:    "quick",
		SkinType:       "combination",
		SkinSensitive:  &no,
		SkinConcerns:   []string{"blackheads"},
		SkinConditions: []string{"none"},
		StyleGoal:      "smart_casual",
		Climate:        "temperate",
		Budget:         "medium",
	}
}

// Bool returns a pointer to b, for the boolean answers.
func Bool(b bool) *bool { return &b }

// JSON is Valid() as a request body.
const JSON = `{"gender":"male","age_range":"25_34","goals":["neat_look","work_image"],
"face_shape":"oval","hair_length":"short","hair_texture":"straight","hair_density":"medium",
"styling_time":"quick","skin_type":"combination","skin_sensitive":false,
"skin_concerns":["blackheads"],"skin_conditions":["none"],
"style_goal":"smart_casual","climate":"temperate","budget":"medium"}`

// Store is an in-memory questionnaire repository.
type Store struct {
	mu     sync.Mutex
	latest map[uuid.UUID]questionnaire.Response
}

func NewStore() *Store { return &Store{latest: map[uuid.UUID]questionnaire.Response{}} }

func (s *Store) Save(_ context.Context, userID uuid.UUID, a questionnaire.Answers) (questionnaire.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := questionnaire.Response{
		ID: uuid.New(), UserID: userID, SchemaVersion: questionnaire.SchemaVersion,
		Answers: a, CreatedAt: time.Now(),
	}
	s.latest[userID] = r
	return r, nil
}

func (s *Store) Latest(_ context.Context, userID uuid.UUID) (questionnaire.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.latest[userID]
	if !ok {
		return questionnaire.Response{}, questionnaire.ErrNotFound
	}
	return r, nil
}

// SetVersion pretends the user's answers were saved under another schema version.
func (s *Store) SetVersion(userID uuid.UUID, version int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.latest[userID]
	r.SchemaVersion = version
	s.latest[userID] = r
}
