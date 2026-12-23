package main

import "errors"

var (
	ErrInvalidPayload = errors.New("Invalid payload")
	ErrInvalidURL     = errors.New("provide a valid url")
	ErrInvalidExpiry  = errors.New("expiry must be in the future")
	ErrAliasTaken     = errors.New("alias already in use")

	ErrInvalidAlias   = errors.New("Invalid Alias")
	ErrNotFound       = errors.New("ShortCode not found")
	ErrExpired        = errors.New("ShortCode expired")
	ErrDuplicateEntry = errors.New("Duplicate Entry")

	ErrMaxSize = errors.New("Max Size Payload")
)
