package handlers

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

type Operations string

const (
	OpDeposit  Operations = "DEPOSIT"
	OpWithdraw Operations = "WITHDRAW"
)

func (op *Operations) UnmarshalJSON(b []byte) error {
	// Строки в JSON обернуты в двойные кавычки. Экранирование символов внутри нас не интересует
	s := strings.TrimPrefix(string(b), `"`)
	s = strings.TrimSuffix(s, `"`)

	switch Operations(s) {
	case OpDeposit, OpWithdraw:
		*op = Operations(s)
		return nil
	default:
		return errors.New("unknown balance update operation")
	}
}

type UpdateBalanceRbo struct {
	WalletId  uuid.UUID  `json:"valletId" validate:"required"`
	Operation Operations `json:"operationType" validate:"required"`
	Amount    uint64     `json:"amount" validate:"required"`
}

// Принято решение возвращать значение баланса после апдейта чтобы не делать лишний Get запрос
type BalanceDto struct {
	Balance uint64 `json:"balance" validate:"required"`
}
