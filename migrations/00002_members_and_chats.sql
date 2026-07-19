-- +goose Up
-- +goose StatementBegin
CREATE TABLE members (
    telegram_id         BIGINT      PRIMARY KEY,
    callsign            TEXT        NULL,
    callsign_normalized TEXT        NULL UNIQUE,
    role                SMALLINT    NOT NULL DEFAULT 1 CHECK (role BETWEEN 1 AND 3),
    first_name          TEXT        NOT NULL DEFAULT '',
    last_name           TEXT        NOT NULL DEFAULT '',
    username            TEXT        NOT NULL DEFAULT '',
    active              BOOLEAN     NOT NULL DEFAULT true,
    reserved            BOOLEAN     NOT NULL DEFAULT false,
    created_at          TIMESTAMPTZ NOT NULL,
    updated_at          TIMESTAMPTZ NOT NULL,
    deactivated_at      TIMESTAMPTZ NULL,
    qualified_until     TIMESTAMPTZ NULL,
    CONSTRAINT members_active_has_callsign CHECK (active = false OR callsign IS NOT NULL),
    CONSTRAINT members_callsign_pair CHECK ((callsign IS NULL) = (callsign_normalized IS NULL))
);
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN members.role IS '1=user, 2=admin, 3=creator; mirrors identity.v1.Role';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN members.callsign IS 'Stored as typed; NULL releases the call sign for reuse';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN members.callsign_normalized IS 'Comparison key derived in the application; uniqueness is enforced on it';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN members.deactivated_at IS 'Set when active turns false, cleared on reactivation';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN members.qualified_until IS 'Participation qualification expiry; NULL means never granted';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE chats (
    id          SMALLINT    PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    telegram_id BIGINT      NOT NULL,
    chat_type   TEXT        NOT NULL,
    title       TEXT        NOT NULL DEFAULT '',
    thread_id   BIGINT      NULL,
    active      BOOLEAN     NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL
);
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE chats IS 'Singleton guarded by CHECK (id = 1); a single row holds the bound chat';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN chats.active IS 'False means unbound; rows are never removed';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN chats.thread_id IS 'Optional topic thread inside the chat';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS chats;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS members;
-- +goose StatementEnd
