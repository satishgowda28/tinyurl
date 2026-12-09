-- +goose Up
-- +goose StatementBegin
ALTER TABLE urldata ADD CONSTRAINT short_code_not_empty CHECK (short_code <> '');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE urldata DROP CONSTRAINT short_code_not_empty;
-- +goose StatementEnd
