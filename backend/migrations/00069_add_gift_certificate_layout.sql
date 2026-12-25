-- +goose Up
ALTER TABLE gift_certificates
    ADD COLUMN layout JSONB NOT NULL DEFAULT '{}'::jsonb;

-- +goose Down
ALTER TABLE gift_certificates DROP COLUMN layout;
