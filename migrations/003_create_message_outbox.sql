CREATE TABLE message_outbox (
    message_id      UUID PRIMARY KEY REFERENCES messages (message_id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at    TIMESTAMPTZ
);

CREATE INDEX message_outbox_pending_idx
    ON message_outbox (next_attempt_at, created_at, message_id)
    WHERE published_at IS NULL;
