-- +goose Up
ALTER TABLE gift_certificates
    ADD COLUMN status TEXT NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid', 'paid', 'completed')),
    ADD COLUMN font_scale INTEGER NOT NULL DEFAULT 100 CHECK (font_scale BETWEEN 70 AND 100);

-- +goose Down
ALTER TABLE gift_certificates DROP COLUMN font_scale, DROP COLUMN status;
