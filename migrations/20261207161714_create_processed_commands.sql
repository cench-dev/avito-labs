-- +goose Up
CREATE TABLE processed_commands (
    command_id UUID PRIMARY KEY,
    trip_id UUID NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX processed_commands_processed_at_idx
    ON processed_commands (processed_at);
-- +goose Down

DROP TABLE processed_commands;