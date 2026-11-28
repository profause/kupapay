-- +goose Up
-- +goose StatementBegin
ALTER TABLE rates
ADD COLUMN direction VARCHAR NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
