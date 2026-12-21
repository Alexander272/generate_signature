-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS signature_templates (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    blocks      JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_signature_templates_blocks_array CHECK (jsonb_typeof(blocks) = 'array')
);

CREATE INDEX IF NOT EXISTS idx_signature_templates_is_active
    ON signature_templates (is_active)
    WHERE is_active = TRUE;

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_signature_templates_updated_at ON signature_templates;
CREATE TRIGGER trg_signature_templates_updated_at
    BEFORE UPDATE ON signature_templates
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_signature_templates_updated_at ON signature_templates;
DROP FUNCTION set_updated_at;
DROP INDEX idx_signature_templates_is_active;
DROP TABLE signature_templates;
-- +goose StatementEnd
