CREATE TABLE IF NOT EXISTS ad_requests (
    id UUID PRIMARY KEY,
    contact_email TEXT NOT NULL,
    link_url TEXT NOT NULL,
    logo_type TEXT NOT NULL,
    logo BYTEA NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL,
    reviewed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS ad_requests_status_created_idx ON ad_requests (status, created_at DESC);
