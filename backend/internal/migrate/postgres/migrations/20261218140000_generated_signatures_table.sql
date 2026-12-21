-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS generated_signatures (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id       UUID NOT NULL REFERENCES signature_templates(id) ON DELETE CASCADE,
    signature_data_id UUID REFERENCES signature_data(id) ON DELETE SET NULL,
    key               TEXT NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Ключ в файловом хранилище глобально уникален: перегенерация того же
    -- ключа обновляет запись (см. Upsert в репозитории).
    CONSTRAINT uq_generated_signatures_key UNIQUE (key)
);

CREATE INDEX IF NOT EXISTS idx_generated_signatures_template_id
    ON generated_signatures (template_id);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_generated_signatures_updated_at ON generated_signatures;
CREATE TRIGGER trg_generated_signatures_updated_at
    BEFORE UPDATE ON generated_signatures
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();
;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_generated_signatures_updated_at ON generated_signatures;

DROP INDEX idx_generated_signatures_template_id;

DROP TABLE generated_signatures;
;
-- +goose StatementEnd
