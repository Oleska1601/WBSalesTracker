-- +goose Up
BEGIN;

CREATE TYPE item_type AS ENUM
(
    'income',  --доход
    'expense'  --расход
);

CREATE TYPE item_category AS ENUM
(
    'electronics',   --электроника
    'clothes',      --одежда
    'books',         --книги
    'home',          --дом
    'sports'         --спорт
);

-- items
CREATE TABLE IF NOT EXISTS items
(
    id          SERIAL PRIMARY KEY,
    amount      DECIMAL(10,2) NOT NULL CHECK (amount > 0),
    description TEXT,
    date        TIMESTAMP WITH TIME ZONE NOT NULL CHECK (date <= CURRENT_TIMESTAMP),
    type        item_type NOT NULL,
    category    item_category NOT NULL,
    created_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP WITH TIME ZONE
);


-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER set_updated_at_item
    BEFORE UPDATE
    ON items
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

COMMIT;

-- +goose Down
BEGIN;

DROP TRIGGER IF EXISTS set_updated_at_item ON items;

DROP FUNCTION IF EXISTS update_updated_at_column;

DROP TABLE IF EXISTS items;

DROP TYPE IF EXISTS item_category;
DROP TYPE IF EXISTS item_type;

COMMIT;

