CREATE TABLE message_templates (
    template_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id   TEXT NOT NULL,
    name        TEXT NOT NULL,
    subject     TEXT NOT NULL,
    content     TEXT NOT NULL,
    channel     SMALLINT NOT NULL CHECK (channel IN (1, 2, 3)),
    status      SMALLINT NOT NULL DEFAULT 1 CHECK (status IN (1, 2)),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
