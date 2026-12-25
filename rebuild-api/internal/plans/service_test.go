package plans_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/plans/planstest"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire/qtest"
)

func newService(limit int) (*plans.Service, *planstest.Store, *qtest.Store, *int) {
	store, answers, woken := planstest.New(), qtest.NewStore(), 0
	return plans.NewService(store, answers, limit, func() { woken++ }), store, answers, &woken
}

func TestEnqueueRequiresQuestionnaire(t *testing.T) {
	ctx, user := context.Background(), uuid.New()
	s, _, answers, _ := newService(3)
	if _, err := s.Enqueue(ctx, user); !errors.Is(err, plans.ErrQuestionnaireRequired) {
		t.Fatalf("no answers: err = %v", err)
	}
	answers.Save(ctx, user, qtest.Valid())
	answers.SetVersion(user, 0)
	if _, err := s.Enqueue(ctx, user); !errors.Is(err, plans.ErrQuestionnaireRequired) {
		t.Fatalf("outdated answers: err = %v", err)
	}
}

func TestEnqueue(t *testing.T) {
	ctx, user := context.Background(), uuid.New()
	s, _, answers, woken := newService(3)
	resp, _ := answers.Save(ctx, user, qtest.Valid())

	p, err := s.Enqueue(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != plans.StatusQueued || p.QuestionnaireResponseID != resp.ID || len(p.Blueprint.HabitKeys) == 0 {
		t.Fatalf("unexpected plan: %+v", p)
	}
	if *woken != 1 {
		t.Fatalf("workers woken %d times, want 1", *woken)
	}
	if _, err := s.Enqueue(ctx, user); !errors.Is(err, plans.ErrBusy) {
		t.Fatalf("second enqueue: err = %v, want ErrBusy", err)
	}
	got, err := s.Current(ctx, user)
	if err != nil || got.ID != p.ID {
		t.Fatalf("Current() = %+v, %v", got, err)
	}
}

func TestDailyLimit(t *testing.T) {
	ctx, user := context.Background(), uuid.New()
	s, store, answers, _ := newService(2)
	answers.Save(ctx, user, qtest.Valid())

	finish := func(fail bool) plans.Plan {
		t.Helper()
		p, err := s.Enqueue(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		claimed, _, _ := store.Claim(ctx)
		if fail {
			store.Fail(ctx, claimed.Lease(), "generation_failed", "")
		} else {
			store.Complete(ctx, claimed.Lease(), planstest.Content(p.Blueprint), plans.Usage{})
		}
		return p
	}

	first := finish(false)
	finish(true) // failures do not count
	finish(false)
	if _, err := s.Enqueue(ctx, user); !errors.Is(err, plans.ErrLimitReached) {
		t.Fatalf("third plan: err = %v, want ErrLimitReached", err)
	}
	// A day later the first plan no longer counts.
	store.SetCreatedAt(first.ID, time.Now().Add(-25*time.Hour))
	if _, err := s.Enqueue(ctx, user); err != nil {
		t.Fatalf("after a day: %v", err)
	}
}

func TestFreeHidesPaidContent(t *testing.T) {
	c := planstest.Content(plans.Blueprint{HabitKeys: []string{"a", "b", "c"}})
	data, err := json.Marshal(plans.Free(c))
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	if strings.Contains(body, "Платная") || strings.Contains(body, `"b"`) || strings.Contains(body, "daily") {
		t.Fatalf("free view leaks paid content: %s", body)
	}
	if !strings.Contains(body, "Бесплатный совет: стрижка") || !strings.Contains(body, `"key":"a"`) {
		t.Fatalf("free view misses teasers or the first habit: %s", body)
	}
}
