package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/nickstrad/mansio/server/internal/front"
)

// controlError is an answer other than ok: a code, a status and a message safe to send.
type controlError struct {
	code   string
	status int
	msg    string
}

func (e *controlError) Error() string { return e.code + ": " + e.msg }

func badRequest(msg string) error { return &controlError{"bad_request", http.StatusBadRequest, msg} }

func classifyControl(err error) *controlError {
	var answer *controlError
	switch {
	case errors.As(err, &answer):
		return answer
	case errors.Is(err, context.DeadlineExceeded):
		return &controlError{"timeout", http.StatusGatewayTimeout, "deadline passed"}
	case errors.Is(err, front.ErrUnavailable):
		return &controlError{"unavailable", http.StatusServiceUnavailable, "retry later"}
	default:
		return nil
	}
}
