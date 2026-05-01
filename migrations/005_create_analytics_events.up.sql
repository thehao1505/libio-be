CREATE TABLE page_view_events (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id UUID        NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    visitor_id TEXT        NOT NULL DEFAULT '',
    device     TEXT        NOT NULL DEFAULT '',
    country    TEXT        NOT NULL DEFAULT '',
    referrer   TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pve_profile_id  ON page_view_events (profile_id);
CREATE INDEX idx_pve_created_at  ON page_view_events (created_at);

CREATE TABLE link_click_events (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    link_item_id UUID        NOT NULL REFERENCES link_items(id) ON DELETE CASCADE,
    profile_id   UUID        NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    visitor_id   TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_lce_link_item_id ON link_click_events (link_item_id);
CREATE INDEX idx_lce_profile_id   ON link_click_events (profile_id);
CREATE INDEX idx_lce_created_at   ON link_click_events (created_at);
