package domain

import "errors"

var (
	ErrProjectNotFound = errors.New("project not found")
	ErrUnauthorized    = errors.New("unauthorized action")
	ErrTaskNotFound    = errors.New("task not found")
)
