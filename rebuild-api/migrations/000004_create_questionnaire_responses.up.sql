-- Every submission is a new row; the latest one is the user's current answers.
-- Older rows stay for analytics and for the plans generated from them.
CREATE TABLE questionnaire_responses (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    schema_version INT NOT NULL,
    answers        JSONB NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX questionnaire_responses_user_created_idx
    ON questionnaire_responses (user_id, created_at DESC);
