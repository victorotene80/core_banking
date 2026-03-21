package application

import "errors"

var (
	ErrHandlerExists     = errors.New("handler already registered for command")
	ErrNilCommand        = errors.New("command cannot be nil")
	ErrHandlerNotFound   = errors.New("handler not found for command")
	ErrInvalidResult     = errors.New("invalid result type")
	ErrNoCorridorFeeRule = errors.New("No fees set")
)
