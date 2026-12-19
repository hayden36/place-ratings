-- +goose Up
CREATE TABLE users
(
    user_id       INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username      VARCHAR(25) UNIQUE NOT NULL,
    password_hash CHAR(60)           NOT NULL
);
CREATE TABLE user_sessions
(
    session_id CHAR(20) PRIMARY KEY NOT NULL,
    user_id    INT                  NOT NULL REFERENCES users ON DELETE CASCADE,
    user_agent TEXT,
    expires_at timestamptz          NOT NULL DEFAULT NOW() + '7 days'
);

CREATE TABLE places
(
    place_id     INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    osm_type     CHAR(1)     NOT NULL,
    osm_id       BIGINT      NOT NULL,
    UNIQUE (osm_type, osm_id),
    type         TEXT        NOT NULL DEFAULT '',
    name         TEXT        NOT NULL DEFAULT '',
    display_name TEXT,
    address      jsonb       NOT NULL DEFAULT '{}',
    lon          FLOAT       NOT NULL,
    lat          FLOAT       NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT NOW(),
    expires_at   timestamptz NOT NULL DEFAULT NOW() + '7 days'
);

CREATE TABLE visits
(
    visit_id   INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    place_id   INT REFERENCES places ON DELETE CASCADE NOT NULL,
    user_id    INT REFERENCES users ON DELETE CASCADE  NOT NULL,
    rating     SMALLINT    DEFAULT NULL CHECK (rating > 0 AND rating <= 10),
    content    TEXT        DEFAULT NULL,
    created_at timestamptz DEFAULT NOW()               NOT NULL,
    visited_at DATE        DEFAULT NOW()               NOT NULL
);

CREATE INDEX ON visits (user_id);
CREATE INDEX ON visits (place_id);
CREATE INDEX ON user_sessions (user_id);

-- +goose Down
DROP TABLE users CASCADE;
DROP TABLE user_sessions;
DROP TABLE places CASCADE;
DROP TABLE visits;