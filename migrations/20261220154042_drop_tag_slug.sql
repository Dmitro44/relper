-- +goose Up
-- +goose StatementBegin
ALTER TABLE tags DROP COLUMN IF EXISTS slug;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tags ADD COLUMN IF NOT EXISTS slug text;
UPDATE tags SET slug = name WHERE slug IS NULL;
ALTER TABLE tags ALTER COLUMN slug SET NOT NULL;
ALTER TABLE tags DROP CONSTRAINT IF EXISTS tags_slug_key;
ALTER TABLE tags ADD CONSTRAINT tags_slug_key UNIQUE (slug);
-- +goose StatementEnd
