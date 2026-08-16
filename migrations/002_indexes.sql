CREATE INDEX IF NOT EXISTS idx_repairs_community_status ON repairs(community_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_repairs_creator ON repairs(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_repairs_tags ON repairs USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_repair_time ON comments(repair_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_community_time ON audit_events(community_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
