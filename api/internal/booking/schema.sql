CREATE TABLE IF NOT EXISTS event_types (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    title text NOT NULL CHECK (btrim(title) <> ''),
    description text,
    duration_minutes integer NOT NULL CHECK (duration_minutes BETWEEN 1 AND 540)
);
