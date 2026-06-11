-- +goose Up

CREATE TABLE wallets(
  uuid UUID PRIMARY KEY,
  balance BIGINT NOT NULL
);

-- +goose Down

DROP TABLE IF EXISTS wallets;