
-- +goose Up
-- +goose StatementBegin

ALTER TABLE expenses
    ADD COLUMN user_id BIGINT NOT NULL;

ALTER TABLE budgets
    ADD COLUMN user_id BIGINT NOT NULL;

ALTER TABLE budgets
    DROP CONSTRAINT budgets_category_key;

ALTER TABLE budgets
    ADD CONSTRAINT budgets_user_id_category_key
    UNIQUE (user_id, category);

CREATE INDEX idx_expenses_user_id
    ON expenses(user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_expenses_user_id;

ALTER TABLE budgets
    DROP CONSTRAINT IF EXISTS budgets_user_id_category_key;

ALTER TABLE budgets
    ADD CONSTRAINT budgets_category_key UNIQUE (category);

ALTER TABLE expenses
    DROP COLUMN user_id;

ALTER TABLE budgets
    DROP COLUMN user_id;

-- +goose StatementEnd
