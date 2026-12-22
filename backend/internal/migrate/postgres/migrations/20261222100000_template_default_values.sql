-- Общие значения полей шаблона (companyName/companyWebsite/companyLogoUrl и др.):
-- заполняются один раз на шаблоне и подмешиваются под значения строки при рендере,
-- чтобы не повторять одинаковые данные в каждой строке/CSV.
-- +goose Up
-- +goose StatementBegin
ALTER TABLE signature_templates
    ADD COLUMN IF NOT EXISTS default_values JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE signature_templates
    ADD CONSTRAINT chk_signature_templates_default_values_object
    CHECK (jsonb_typeof(default_values) = 'object');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE signature_templates DROP CONSTRAINT IF EXISTS chk_signature_templates_default_values_object;
ALTER TABLE signature_templates DROP COLUMN IF EXISTS default_values;
-- +goose StatementEnd
