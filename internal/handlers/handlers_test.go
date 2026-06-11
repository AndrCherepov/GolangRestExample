package handlers_test

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"rest_example/gen/mocks"
	"rest_example/internal/handlers"
	"rest_example/internal/repo"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type testSuite struct {
	suite.Suite
	repo    *mocks.MockRepo
	handler handlers.WalletHandler

	mux *http.ServeMux
}

func (s *testSuite) SetupTest() {
	s.repo = mocks.NewMockRepo(s.T())

	s.handler = *handlers.NewWalletHandler(s.repo)

	s.mux = http.NewServeMux()
	s.mux.Handle("POST /api/v1/wallet", handlers.WrapJSONRequest(s.handler.UpdateWalletBalance))
	s.mux.Handle("GET /api/v1/wallet/{UUID}", handlers.WrapJSONRequest(s.handler.GetWalletBalance))
}

func TestWalletHandlres(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (s *testSuite) TestGet() {
	walletId, err := uuid.NewUUID()
	s.Require().NoError(err)

	balance := rand.Uint64()

	url := "/api/v1/wallet/" + walletId.String()
	req, err := http.NewRequest("GET", url, strings.NewReader(""))
	s.Require().NoError(err)

	s.repo.EXPECT().GetBalance(mock.Anything, mock.Anything).Return(balance, nil)

	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	s.Require().Equal(http.StatusOK, rr.Code)

	dto := handlers.BalanceDto{}
	err = json.Unmarshal(rr.Body.Bytes(), &dto)
	s.Require().NoError(err)
	s.Require().Equal(balance, dto.Balance)
}

func (s *testSuite) TestGetNotFound() {
	walletId, err := uuid.NewUUID()
	s.Require().NoError(err)

	url := "/api/v1/wallet/" + walletId.String()
	req, err := http.NewRequest("GET", url, strings.NewReader(""))
	s.Require().NoError(err)

	s.repo.EXPECT().GetBalance(mock.Anything, walletId).Return(0, repo.ErrNotFound)

	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	s.Require().Equal(http.StatusNotFound, rr.Code)
}

func (s *testSuite) TestUpdateDepositOk() {
	walletId, err := uuid.NewUUID()
	s.Require().NoError(err)

	balance := rand.Uint64()
	amount := rand.Int63()
	if amount == 0 {
		amount++
	}

	rbo := &handlers.UpdateBalanceRbo{
		WalletId:  walletId,
		Operation: handlers.OpDeposit,
		Amount:    uint64(amount),
	}

	body, err := json.Marshal(rbo)
	s.Require().NoError(err)

	url := "/api/v1/wallet"
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	s.Require().NoError(err)

	s.repo.EXPECT().UpdateBalance(mock.Anything, walletId, amount).Return(balance, nil)

	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	s.Require().Equal(http.StatusOK, rr.Code)

	dto := handlers.BalanceDto{}
	err = json.Unmarshal(rr.Body.Bytes(), &dto)
	s.Require().NoError(err)
	s.Require().Equal(dto.Balance, balance)
}

func (s *testSuite) TestUpdateDepositZeroAmountOptimization() {
	walletId, err := uuid.NewUUID()
	s.Require().NoError(err)

	balance := rand.Uint64()

	rbo := &handlers.UpdateBalanceRbo{
		WalletId:  walletId,
		Operation: handlers.OpDeposit,
		Amount:    uint64(0),
	}

	body, err := json.Marshal(rbo)
	s.Require().NoError(err)

	url := "/api/v1/wallet"
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	s.Require().NoError(err)

	s.repo.EXPECT().GetBalance(mock.Anything, walletId).Return(balance, nil)

	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	s.Require().Equal(http.StatusOK, rr.Code)

	dto := handlers.BalanceDto{}
	err = json.Unmarshal(rr.Body.Bytes(), &dto)
	s.Require().NoError(err)
	s.Require().Equal(dto.Balance, balance)
}

func (s *testSuite) TestUpdateDepositNotFound() {
	walletId, err := uuid.NewUUID()
	s.Require().NoError(err)

	amount := rand.Int63()
	if amount == 0 {
		amount++
	}

	rbo := &handlers.UpdateBalanceRbo{
		WalletId:  walletId,
		Operation: handlers.OpDeposit,
		Amount:    uint64(amount),
	}

	body, err := json.Marshal(rbo)
	s.Require().NoError(err)

	url := "/api/v1/wallet"
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	s.Require().NoError(err)

	s.repo.EXPECT().UpdateBalance(mock.Anything, walletId, amount).Return(0, repo.ErrNotFound)

	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	s.Require().Equal(http.StatusNotFound, rr.Code)
}

func (s *testSuite) TestUpdateDepositInsufficientFunds() {
	walletId, err := uuid.NewUUID()
	s.Require().NoError(err)

	amount := rand.Int63()
	if amount == 0 {
		amount++
	}

	rbo := &handlers.UpdateBalanceRbo{
		WalletId:  walletId,
		Operation: handlers.OpDeposit,
		Amount:    uint64(amount),
	}

	body, err := json.Marshal(rbo)
	s.Require().NoError(err)

	url := "/api/v1/wallet"
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	s.Require().NoError(err)

	s.repo.EXPECT().UpdateBalance(mock.Anything, walletId, amount).Return(0, repo.ErrInsufficientFunds)

	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	s.Require().Equal(http.StatusBadRequest, rr.Code)
}
