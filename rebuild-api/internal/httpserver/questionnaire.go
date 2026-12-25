package httpserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/questionnaire"
)

type QuestionnaireStore interface {
	Save(ctx context.Context, userID uuid.UUID, a questionnaire.Answers) (questionnaire.Response, error)
	Latest(ctx context.Context, userID uuid.UUID) (questionnaire.Response, error)
}

type schemaResponse struct {
	Version   int                      `json:"version"`
	Questions []questionnaire.Question `json:"questions"`
}

type answersResponse struct {
	SchemaVersion int                   `json:"schema_version"`
	Answers       questionnaire.Answers `json:"answers"`
	CreatedAt     time.Time             `json:"created_at"`
	// Outdated answers were saved under an older questionnaire and must be
	// filled in again before generating a plan.
	Outdated bool `json:"outdated"`
}

func (s *server) questionnaireSchema(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, schemaResponse{Version: questionnaire.SchemaVersion, Questions: questionnaire.Schema})
}

func (s *server) getAnswers(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	resp, err := s.questionnaire.Latest(r.Context(), currentUser(r))
	if errors.Is(err, questionnaire.ErrNotFound) {
		writeError(w, http.StatusNotFound, "questionnaire_not_found")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAnswersResponse(resp))
}

func (s *server) saveAnswers(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var a questionnaire.Answers
	if !readJSON(w, r, &a) {
		return
	}
	var verr *questionnaire.ValidationError
	if err := a.Validate(); errors.As(err, &verr) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_answers", "fields": verr.Fields})
		return
	}
	resp, err := s.questionnaire.Save(r.Context(), currentUser(r), a)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAnswersResponse(resp))
}

func toAnswersResponse(r questionnaire.Response) answersResponse {
	return answersResponse{
		SchemaVersion: r.SchemaVersion,
		Answers:       r.Answers,
		CreatedAt:     r.CreatedAt,
		Outdated:      r.SchemaVersion != questionnaire.SchemaVersion,
	}
}
