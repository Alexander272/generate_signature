-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS signature_data (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID REFERENCES signature_templates(id) ON DELETE SET NULL,
    name        TEXT NOT NULL DEFAULT '',
    values      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_signature_data_values_object CHECK (jsonb_typeof(values) = 'object')
);

CREATE INDEX IF NOT EXISTS idx_signature_data_template_id
    ON signature_data (template_id);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_signature_data_updated_at ON signature_data;
CREATE TRIGGER trg_signature_data_updated_at
    BEFORE UPDATE ON signature_data
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_signature_data_updated_at ON signature_data;

DROP INDEX idx_signature_data_template_id;

DROP TABLE signature_data;
-- +goose StatementEnd
