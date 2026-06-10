package handlers

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func UpdateWalletBalance(_ requestContext, in *UpdateBalanceRbo) (*BalanceDto, error) {
	respDto := &BalanceDto{}

	// TODO: Добавить обработку баланса
	if in.Amount != 0 {
		return nil, errors.New("balance update unsupported")
	}

	return respDto, nil
}

func GetWalletBalance(ctx requestContext, _ any) (*BalanceDto, error) {
	walletUUID := ctx.Request.PathValue("UUID")

	_, err := uuid.Parse(walletUUID)
	if err != nil {
		return nil, fmt.Errorf("incorrect uuid: %w", err)
	}

	return nil, errors.New("Balance getting unsupported")
}
