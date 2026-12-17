CREATE TABLE messages (
    message_id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id   UUID NOT NULL REFERENCES message_templates (template_id),
    recipient     TEXT NOT NULL,
    template_data JSONB NOT NULL CHECK (jsonb_typeof(template_data) = 'object'),
    status        TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'sent', 'failed')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    available_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    attempts      BIGINT NOT NULL DEFAULT 0
);
