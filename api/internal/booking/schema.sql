CREATE TABLE IF NOT EXISTS event_types (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    title text NOT NULL CHECK (btrim(title) <> ''),
    description text,
    duration_minutes integer NOT NULL CHECK (duration_minutes BETWEEN 1 AND 540)
);

CREATE TABLE IF NOT EXISTS bookings (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    event_type_id text NOT NULL REFERENCES event_types(id),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL CHECK (ends_at > starts_at),
    guest_name text NOT NULL,
    guest_email text NOT NULL,
    comment text,
    CONSTRAINT bookings_no_overlap EXCLUDE USING gist (tstzrange(starts_at, ends_at, '[)') WITH &&)
);
