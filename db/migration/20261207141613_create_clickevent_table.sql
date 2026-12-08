-- +goose Up
-- +goose StatementBegin
CREATE TABLE click_events(
  time_stamp TIMESTAMP NOT NULL DEFAULT NOW(),
  short_code TEXT NOT NULL,
  ip_address TEXT NOT NULL,
  user_agent TEXT NOT NULL,
  referrer TEXT NOT NULL,
  country TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  FOREIGN KEY (short_code) REFERENCES urldata(short_code)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE click_events;
-- +goose StatementEnd
