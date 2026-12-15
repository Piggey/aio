package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"

	"github.com/Piggey/aio"
)

// APIError to cialo kazdej odpowiedzi z bledem.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Debug   string `json:"debug,omitempty"`
}

// InsufficientFundsError to blad domenowy niosacy dodatkowe dane.
type InsufficientFundsError struct {
	Balance int
}

func (e InsufficientFundsError) Error() string {
	return fmt.Sprintf("insufficient funds: balance %d", e.Balance)
}

var ErrAccountNotFound = errors.New("account not found")

type (
	AccountRequest struct {
		ID int `path:"id" validate:"gt=0" json:"-" xml:"-"`
	}

	AccountResponse struct {
		ID      int `json:"id"`
		Balance int `json:"balance"`
	}
)

func errorMapper(ctx context.Context, httperr aio.HTTPError, debug bool) APIError {
	apiErr := APIError{Message: httperr.Title}

	insufficientFunds, isInsufficientFunds := errors.AsType[InsufficientFundsError](httperr.Err)

	switch {
	case isInsufficientFunds:
		apiErr.Code = "insufficient_funds"
		apiErr.Message = fmt.Sprintf("na koncie jest tylko %d", insufficientFunds.Balance)
	case errors.Is(httperr.Err, ErrAccountNotFound), httperr.Status == http.StatusNotFound:
		apiErr.Code = "not_found"
	case httperr.Status == http.StatusBadRequest:
		apiErr.Code = "invalid_request"
	case httperr.Status >= http.StatusInternalServerError:
		apiErr.Code = "internal"
	default:
		apiErr.Code = "error"
	}

	if debug && httperr.Err != nil {
		apiErr.Debug = httperr.Err.Error()
	}

	return apiErr
}

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	app := aio.New(
		"errors example", "v1.0.0",
		aio.WithDebug(true),
		aio.WithErrorMapper(errorMapper),
		aio.WithEndpointOptions(aio.WithErrorStatusCodes(http.StatusBadRequest, http.StatusInternalServerError)),
	)

	app.Get("/accounts/{id}", func(ctx context.Context, req AccountRequest) (AccountResponse, error) {
		switch req.ID {
		case 1:
			return AccountResponse{ID: 1, Balance: 100}, nil
		case 3:
			return AccountResponse{}, aio.Error(http.StatusPaymentRequired, "Payment Required", InsufficientFundsError{Balance: 5})
		case 4:
			return AccountResponse{}, fmt.Errorf("polaczenie z baza zerwane")
		default:
			return AccountResponse{}, aio.Error(http.StatusNotFound, "Account not found", ErrAccountNotFound)
		}
	}, aio.WithErrorStatusCodes(http.StatusNotFound, http.StatusPaymentRequired))

	err := app.Run(":8080")
	if err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
