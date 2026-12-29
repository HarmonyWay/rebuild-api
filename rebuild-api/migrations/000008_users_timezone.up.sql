-- IANA time zone name (e.g. Europe/Moscow), not an offset: offsets change with
-- daylight saving time and laws. Used to tell the user's local date and time.
ALTER TABLE users ADD COLUMN timezone TEXT NOT NULL DEFAULT 'Europe/Moscow';
