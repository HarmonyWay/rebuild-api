-- One row per user per day: the habits of the plan that day and which were done.
CREATE TABLE checkins (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    plan_id          UUID NOT NULL REFERENCES plans (id) ON DELETE CASCADE,
    -- The user's local date, as sent by the client.
    checkin_date     DATE NOT NULL,
    -- Every habit of the plan that day: {"skincare_am": true, "spf": false}.
    -- Kept whole so history stays right after the plan changes.
    completed_habits JSONB NOT NULL,
    -- Number of true values in completed_habits; streaks are counted from it.
    completed_count  INT NOT NULL CHECK (completed_count >= 0),
    note             TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, checkin_date)
);

CREATE TRIGGER checkins_set_updated_at
    BEFORE UPDATE ON checkins
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
