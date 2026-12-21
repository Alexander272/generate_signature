-- +goose Up
-- +goose StatementBegin
-- Уникальность названия шаблона без учёта регистра: в списке шаблонов
-- дублирующиеся имена неотличимы для пользователя. Если в БД уже лежат
-- дубли, миграция упадёт — сначала переименовать их вручную.
CREATE UNIQUE INDEX IF NOT EXISTS idx_signature_templates_name_unique
    ON signature_templates ((lower(name)));
;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_signature_templates_name_unique;
;
-- +goose StatementEnd
