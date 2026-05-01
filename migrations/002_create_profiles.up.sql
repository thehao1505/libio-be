CREATE TABLE profiles (
    id                   UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              UUID        NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    username             TEXT        NOT NULL UNIQUE,
    display_name         TEXT        NOT NULL DEFAULT '',
    bio                  TEXT        NOT NULL DEFAULT '',
    avatar_url           TEXT        NOT NULL DEFAULT '',
    theme_config         JSONB       NOT NULL DEFAULT '{}',
    is_public            BOOLEAN     NOT NULL DEFAULT TRUE,
    username_changed_at  TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at           TIMESTAMPTZ
);

CREATE INDEX idx_profiles_username ON profiles (username);
CREATE INDEX idx_profiles_user_id  ON profiles (user_id);
