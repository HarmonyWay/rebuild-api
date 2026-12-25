CREATE TABLE plans (
    id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                   UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    questionnaire_response_id UUID NOT NULL REFERENCES questionnaire_responses (id) ON DELETE CASCADE,
    status                    TEXT NOT NULL CHECK (status IN ('queued', 'generating', 'ready', 'failed')),
    -- Built from the answers when the plan is queued, so a retry uses the same input.
    blueprint                 JSONB NOT NULL,
    -- Full generated plan; the API decides which part the user may see.
    content                   JSONB,
    llm_model                 TEXT,
    prompt_tokens             INT,
    completion_tokens         INT,
    -- How many times a worker has taken the plan; guards against endless retries.
    attempts                  INT NOT NULL DEFAULT 0,
    -- error_code is safe to show to the user; error is internal detail.
    error_code                TEXT,
    error                     TEXT,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at                TIMESTAMPTZ,
    finished_at               TIMESTAMPTZ,
    CHECK ((status = 'ready') = (content IS NOT NULL))
);

CREATE INDEX plans_user_created_idx ON plans (user_id, created_at DESC);
-- At most one generation in progress per user: a second enqueue fails atomically.
CREATE UNIQUE INDEX plans_one_active_per_user ON plans (user_id)
    WHERE status IN ('queued', 'generating');
CREATE INDEX plans_queue_idx ON plans (created_at) WHERE status = 'queued';

CREATE TRIGGER plans_set_updated_at
    BEFORE UPDATE ON plans
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
