CREATE TABLE link_items (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id  UUID        NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    title       TEXT        NOT NULL,
    url         TEXT        NOT NULL,
    icon        TEXT        NOT NULL DEFAULT '',
    order_index INT         NOT NULL DEFAULT 0,
    is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
    click_count BIGINT      NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_link_items_profile_id  ON link_items (profile_id);
CREATE INDEX idx_link_items_deleted_at  ON link_items (deleted_at);
CREATE INDEX idx_link_items_order       ON link_items (profile_id, order_index);
