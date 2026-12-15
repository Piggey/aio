package aio

import (
	"fmt"
	"net/http"
)

// HTTPError is an error with the HTTP status code it should be answered with.
// Handlers and middlewares return it to end the request with Status;
// any other error is answered with 500. The response body is created by the error mapper of the App.
type HTTPError struct {
	Status int
	Title  string
	Err    error
}

func (e HTTPError) Error() string {
	if e.Err == nil {
		return e.Title
	}

	return fmt.Sprintf("%s: %s", e.Title, e.Err)
}

func (e HTTPError) Unwrap() error {
	return e.Err
}

func Error(status int, title string, err error) HTTPError {
	return HTTPError{
		Status: status,
		Title:  title,
		Err:    err,
	}
}

var (
	ErrBadRequest                   error = Error(http.StatusBadRequest, http.StatusText(http.StatusBadRequest), nil)
	ErrUnauthorized                 error = Error(http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), nil)
	ErrPaymentRequired              error = Error(http.StatusPaymentRequired, http.StatusText(http.StatusPaymentRequired), nil)
	ErrForbidden                    error = Error(http.StatusForbidden, http.StatusText(http.StatusForbidden), nil)
	ErrNotFound                     error = Error(http.StatusNotFound, http.StatusText(http.StatusNotFound), nil)
	ErrMethodNotAllowed             error = Error(http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed), nil)
	ErrNotAcceptable                error = Error(http.StatusNotAcceptable, http.StatusText(http.StatusNotAcceptable), nil)
	ErrProxyAuthRequired            error = Error(http.StatusProxyAuthRequired, http.StatusText(http.StatusProxyAuthRequired), nil)
	ErrRequestTimeout               error = Error(http.StatusRequestTimeout, http.StatusText(http.StatusRequestTimeout), nil)
	ErrConflict                     error = Error(http.StatusConflict, http.StatusText(http.StatusConflict), nil)
	ErrGone                         error = Error(http.StatusGone, http.StatusText(http.StatusGone), nil)
	ErrLengthRequired               error = Error(http.StatusLengthRequired, http.StatusText(http.StatusLengthRequired), nil)
	ErrPreconditionFailed           error = Error(http.StatusPreconditionFailed, http.StatusText(http.StatusPreconditionFailed), nil)
	ErrRequestEntityTooLarge        error = Error(http.StatusRequestEntityTooLarge, http.StatusText(http.StatusRequestEntityTooLarge), nil)
	ErrRequestURITooLong            error = Error(http.StatusRequestURITooLong, http.StatusText(http.StatusRequestURITooLong), nil)
	ErrUnsupportedMediaType         error = Error(http.StatusUnsupportedMediaType, http.StatusText(http.StatusUnsupportedMediaType), nil)
	ErrRequestedRangeNotSatisfiable error = Error(http.StatusRequestedRangeNotSatisfiable, http.StatusText(http.StatusRequestedRangeNotSatisfiable), nil)
	ErrExpectationFailed            error = Error(http.StatusExpectationFailed, http.StatusText(http.StatusExpectationFailed), nil)
	ErrTeapot                       error = Error(http.StatusTeapot, http.StatusText(http.StatusTeapot), nil)
	ErrMisdirectedRequest           error = Error(http.StatusMisdirectedRequest, http.StatusText(http.StatusMisdirectedRequest), nil)
	ErrUnprocessableEntity          error = Error(http.StatusUnprocessableEntity, http.StatusText(http.StatusUnprocessableEntity), nil)
	ErrLocked                       error = Error(http.StatusLocked, http.StatusText(http.StatusLocked), nil)
	ErrFailedDependency             error = Error(http.StatusFailedDependency, http.StatusText(http.StatusFailedDependency), nil)
	ErrTooEarly                     error = Error(http.StatusTooEarly, http.StatusText(http.StatusTooEarly), nil)
	ErrUpgradeRequired              error = Error(http.StatusUpgradeRequired, http.StatusText(http.StatusUpgradeRequired), nil)
	ErrPreconditionRequired         error = Error(http.StatusPreconditionRequired, http.StatusText(http.StatusPreconditionRequired), nil)
	ErrTooManyRequests              error = Error(http.StatusTooManyRequests, http.StatusText(http.StatusTooManyRequests), nil)
	ErrRequestHeaderFieldsTooLarge  error = Error(http.StatusRequestHeaderFieldsTooLarge, http.StatusText(http.StatusRequestHeaderFieldsTooLarge), nil)
	ErrUnavailableForLegalReasons   error = Error(http.StatusUnavailableForLegalReasons, http.StatusText(http.StatusUnavailableForLegalReasons), nil)

	ErrInternalServerError           error = Error(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), nil)
	ErrNotImplemented                error = Error(http.StatusNotImplemented, http.StatusText(http.StatusNotImplemented), nil)
	ErrBadGateway                    error = Error(http.StatusBadGateway, http.StatusText(http.StatusBadGateway), nil)
	ErrServiceUnavailable            error = Error(http.StatusServiceUnavailable, http.StatusText(http.StatusServiceUnavailable), nil)
	ErrGatewayTimeout                error = Error(http.StatusGatewayTimeout, http.StatusText(http.StatusGatewayTimeout), nil)
	ErrHTTPVersionNotSupported       error = Error(http.StatusHTTPVersionNotSupported, http.StatusText(http.StatusHTTPVersionNotSupported), nil)
	ErrVariantAlsoNegotiates         error = Error(http.StatusVariantAlsoNegotiates, http.StatusText(http.StatusVariantAlsoNegotiates), nil)
	ErrInsufficientStorage           error = Error(http.StatusInsufficientStorage, http.StatusText(http.StatusInsufficientStorage), nil)
	ErrLoopDetected                  error = Error(http.StatusLoopDetected, http.StatusText(http.StatusLoopDetected), nil)
	ErrNotExtended                   error = Error(http.StatusNotExtended, http.StatusText(http.StatusNotExtended), nil)
	ErrNetworkAuthenticationRequired error = Error(http.StatusNetworkAuthenticationRequired, http.StatusText(http.StatusNetworkAuthenticationRequired), nil)
)
