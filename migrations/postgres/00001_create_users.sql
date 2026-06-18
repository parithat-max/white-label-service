-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
    id         UUID PRIMARY KEY,
    email      TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ResolveUser (GET /v1/users/:id) and the unique-email guard on POST.
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
-- +goose StatementEnd

-- +goose StatementBegin
-- Seed five demo users. UUIDs are deterministic so smoke tests can pin them.
INSERT INTO users (id, email, name, created_at, updated_at) VALUES
    ('11111111-1111-1111-1111-111111111111', 'alice@white-label.example', 'Alice Aekplakorn',  now() - interval '5 days', now() - interval '5 days'),
    ('22222222-2222-2222-2222-222222222222', 'bob@white-label.example',   'Bob Boonsong',        now() - interval '4 days', now() - interval '4 days'),
    ('33333333-3333-3333-3333-333333333333', 'carol@white-label.example', 'Carol Charoenphon',   now() - interval '3 days', now() - interval '3 days'),
    ('44444444-4444-4444-4444-444444444444', 'dave@white-label.example',  'Dave Dechawat',       now() - interval '2 days', now() - interval '2 days'),
    ('55555555-5555-5555-5555-555555555555', 'eve@white-label.example',   'Eve Ekkachai',        now() - interval '1 day',  now() - interval '1 day')
ON CONFLICT (email) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users;
-- +goose StatementEnd