-- +goose Up
-- +goose StatementBegin
CREATE TABLE numbers (
    id BIGSERIAL PRIMARY KEY,
    value INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS numbers;
-- +goose StatementEnd
