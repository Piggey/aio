package aio

import "context"

// ProblemDetails is the default error response body, see RFC 9457.
type ProblemDetails struct {
	Title  string `json:"title" xml:"title"`
	Status int    `json:"status" xml:"status"`
	Detail string `json:"detail,omitempty" xml:"detail,omitempty"`
}

// problemDetailsMapper is the default error mapper of the App.
// Detail is filled with the message of HTTPError.Err only in debug, so internal errors don't leak to the client.
func problemDetailsMapper(ctx context.Context, err HTTPError, debug bool) ProblemDetails {
	pd := ProblemDetails{
		Title:  err.Title,
		Status: err.Status,
	}

	if debug && err.Err != nil {
		pd.Detail = err.Err.Error()
	}

	return pd
}
