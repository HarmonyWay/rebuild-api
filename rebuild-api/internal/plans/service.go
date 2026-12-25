package plans

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/questionnaire"
)

var (
	// ErrQuestionnaireRequired means there are no answers to build a plan
	// from, or they were saved under an older questionnaire.
	ErrQuestionnaireRequired = errors.New("questionnaire must be completed first")
	ErrLimitReached          = errors.New("daily plan generation limit reached")
)

// limitWindow is the period the daily generation limit counts over.
const limitWindow = 24 * time.Hour

type Store interface {
	Create(ctx context.Context, userID, responseID uuid.UUID, bp Blueprint) (Plan, error)
	Latest(ctx context.Context, userID uuid.UUID) (Plan, error)
	CountSince(ctx context.Context, userID uuid.UUID, since time.Time) (int, error)
}

type AnswerStore interface {
	Latest(ctx context.Context, userID uuid.UUID) (questionnaire.Response, error)
}

type Service struct {
	plans      Store
	answers    AnswerStore
	dailyLimit int
	// onEnqueue wakes a worker so a new plan does not wait for the next poll.
	onEnqueue func()
	now       func() time.Time
}

func NewService(plans Store, answers AnswerStore, dailyLimit int, onEnqueue func()) *Service {
	if onEnqueue == nil {
		onEnqueue = func() {}
	}
	return &Service{plans: plans, answers: answers, dailyLimit: dailyLimit, onEnqueue: onEnqueue, now: time.Now}
}

// Enqueue queues a plan built from the user's current answers and returns at
// once; a worker generates it. It fails with ErrQuestionnaireRequired,
// ErrBusy or ErrLimitReached.
func (s *Service) Enqueue(ctx context.Context, userID uuid.UUID) (Plan, error) {
	resp, err := s.answers.Latest(ctx, userID)
	if errors.Is(err, questionnaire.ErrNotFound) {
		return Plan{}, ErrQuestionnaireRequired
	}
	if err != nil {
		return Plan{}, err
	}
	if resp.SchemaVersion != questionnaire.SchemaVersion {
		return Plan{}, ErrQuestionnaireRequired
	}

	// Checked before the limit, so a user waiting for a plan hears "in progress".
	latest, err := s.plans.Latest(ctx, userID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Plan{}, err
	}
	if err == nil && latest.Active() {
		return Plan{}, ErrBusy
	}
	n, err := s.plans.CountSince(ctx, userID, s.now().Add(-limitWindow))
	if err != nil {
		return Plan{}, err
	}
	if n >= s.dailyLimit {
		return Plan{}, ErrLimitReached
	}

	plan, err := s.plans.Create(ctx, userID, resp.ID, BuildBlueprint(resp.Answers))
	if err != nil {
		return Plan{}, err
	}
	s.onEnqueue()
	return plan, nil
}

// Current returns the user's latest plan.
func (s *Service) Current(ctx context.Context, userID uuid.UUID) (Plan, error) {
	return s.plans.Latest(ctx, userID)
}

// Active reports whether the plan is still being generated.
func (p Plan) Active() bool {
	return p.Status == StatusQueued || p.Status == StatusGenerating
}

// FreeContent is the part of a plan shown before payment: the summary and
// one recommendation per area. It is built field by field, so paid details
// cannot leak through a new field added to PlanContent.
type FreeContent struct {
	Summary  string      `json:"summary"`
	Haircut  FreeSection `json:"haircut"`
	Skincare FreeSection `json:"skincare"`
	Wardrobe FreeSection `json:"wardrobe"`
	Habit    *FreeHabit  `json:"habit,omitempty"`
}

type FreeSection struct {
	Teaser   string   `json:"teaser"`
	ImageIDs []string `json:"image_ids,omitempty"`
}

type FreeHabit struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func Free(c PlanContent) FreeContent {
	section := func(s Section) FreeSection { return FreeSection{Teaser: s.Teaser, ImageIDs: s.ImageIDs} }
	free := FreeContent{
		Summary:  c.Summary,
		Haircut:  section(c.Haircut),
		Skincare: section(c.Skincare),
		Wardrobe: section(c.Wardrobe),
	}
	if len(c.Habits) > 0 {
		h := c.Habits[0]
		free.Habit = &FreeHabit{Key: h.Key, Title: h.Title, Description: h.Description}
	}
	return free
}
