package handlers

import (
	"context"
	"fmt"
	"math"

	"github.com/google/uuid"
)

type Repo interface {
	UpdateBalance(ctx context.Context, walet uuid.UUID, amount int64) (uint64, error)
	GetBalance(ctx context.Context, wallet uuid.UUID) (uint64, error)
}

type WalletHandler struct {
	repo Repo
}

func NewWalletHandler(r Repo) *WalletHandler {
	return &WalletHandler{repo: r}
}

func (wh *WalletHandler) UpdateWalletBalance(ctx requestContext, in *UpdateBalanceRbo) (*BalanceDto, error) {
	// Операция с нулевой суммой ничего не изменит и может быть обработана как Get
	if in.Amount == 0 {
		balance, err := wh.repo.GetBalance(ctx, in.WalletId)
		if err != nil {
			return nil, fmt.Errorf("repo.UpdateBalance: %w", err)
		}

		return &BalanceDto{Balance: balance}, nil
	}

	// Текущий лимит на единоразовую операцию со счетом примерно равен 8*10^18 (8 квинтиллионов).
	// Лимит можно расширить в два раза, если прокинуть Operation в repo.
	if in.Amount > math.MaxInt64 {
		return nil, fmt.Errorf("operation limit is %d units", math.MaxInt64)
	}

	amount := int64(in.Amount)
	if in.Operation == OpWithdraw {
		amount *= -1
	}

	balance, err := wh.repo.UpdateBalance(ctx, in.WalletId, amount)
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateBalance: %w", err)
	}

	return &BalanceDto{Balance: balance}, nil
}

func (wh *WalletHandler) GetWalletBalance(ctx requestContext, _ any) (*BalanceDto, error) {
	uuidParam := ctx.Request.PathValue("UUID")

	walletUUID, err := uuid.Parse(uuidParam)
	if err != nil {
		return nil, fmt.Errorf("incorrect uuid: %w", err)
	}

	balance, err := wh.repo.GetBalance(ctx, walletUUID)
	if err != nil {
		return nil, fmt.Errorf("repo.UpdateBalance: %w", err)
	}

	return &BalanceDto{Balance: balance}, nil
}
