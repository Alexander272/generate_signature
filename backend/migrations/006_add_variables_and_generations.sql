-- +goose Up
-- Переменные шаблона (схема для редактора и маппинга CSV).
ALTER TABLE templates ADD COLUMN IF NOT EXISTS variables JSONB NOT NULL DEFAULT '[]';

-- Сохранённые наборы данных для массовой генерации.
CREATE TABLE IF NOT EXISTS generations (
    id          SERIAL PRIMARY KEY,
    template_id INT          NOT NULL REFERENCES templates(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL DEFAULT '',
    headers     JSONB        NOT NULL DEFAULT '[]',
    data        JSONB        NOT NULL DEFAULT '[]',
    created_at  TIMESTAMP DEFAULT NOW(),
    updated_at  TIMESTAMP DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS generations;
ALTER TABLE templates DROP COLUMN IF EXISTS variables;