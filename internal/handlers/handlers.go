package handlers

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"rest_example/internal/repo"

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
			if errors.Is(err, repo.ErrNotFound) {
				return nil, makeNotFoundHandlerErr(in.WalletId, err)
			}
			return nil, fmt.Errorf("repo.GetBalance: %w", err)
		}

		return &BalanceDto{Balance: balance}, nil
	}

	// Текущий лимит на единоразовую операцию со счетом примерно равен 8*10^18 (8 квинтиллионов).
	// Лимит можно расширить в два раза, если прокинуть Operation в repo.
	if in.Amount > math.MaxInt64 {
		return nil, HandlerError{
			error:   fmt.Errorf("operation limit is %d units", math.MaxInt64),
			message: fmt.Sprintf("Слишком большая сумма в операции. Операции ограничены суммой до %d", math.MaxInt64),
			status:  http.StatusBadRequest,
		}
	}

	amount := int64(in.Amount)
	if in.Operation == OpWithdraw {
		amount *= -1
	}

	balance, err := wh.repo.UpdateBalance(ctx, in.WalletId, amount)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, makeNotFoundHandlerErr(in.WalletId, err)
		}
		if errors.Is(err, repo.ErrInsufficientFunds) {
			return nil, makeInsuffitientFundsHandlerErr(err)
		}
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
		if errors.Is(err, repo.ErrNotFound) {
			return nil, makeNotFoundHandlerErr(walletUUID, err)
		}

		return nil, fmt.Errorf("repo.UpdateBalance: %w", err)
	}

	return &BalanceDto{Balance: balance}, nil
}

func makeNotFoundHandlerErr(walletId uuid.UUID, err error) HandlerError {
	return HandlerError{
		error:   err,
		message: fmt.Sprintf("Кошелек с uuid %s не найден", walletId.String()),
		status:  http.StatusNotFound,
	}
}

func makeInsuffitientFundsHandlerErr(err error) HandlerError {
	return HandlerError{
		error:   err,
		message: "Недостаточно средств на балансе",
		status:  http.StatusBadRequest,
	}
}
