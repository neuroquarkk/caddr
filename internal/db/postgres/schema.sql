CREATE TABLE IF NOT EXISTS blobs (
    hash CHAR(64) PRIMARY KEY,
    size_bytes BIGINT NOT NULL,
    ref_count BIGINT NOT NULL DEFAULT 0 CHECK (ref_count >= 0),
    unref_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS metadata (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hash CHAR(64) NOT NULL REFERENCES blobs(hash),
    content_type TEXT NOT NULL DEFAULT 'application/octet-stream'
        CHECK (content_type <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS refs (
    name TEXT PRIMARY KEY,
    target UUID NOT NULL REFERENCES metadata(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
