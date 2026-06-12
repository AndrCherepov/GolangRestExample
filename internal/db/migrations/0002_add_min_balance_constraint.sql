-- +goose Up

ALTER TABLE wallets 
ADD CONSTRAINT wallets_balance_check 
CHECK (balance >= 0);

-- +goose Down
ALTER TABLE wallets 
DROP CONSTRAINT IF EXISTS wallets_balance_check;