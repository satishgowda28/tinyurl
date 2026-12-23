package main

import "errors"

/*
┌─────────────────────────┬────────┬──────────────────────┐
│          Error          │ Status │    Client message    │
├─────────────────────────┼────────┼──────────────────────┤
│ *PublicError            │ custom │ its Msg (first)      │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrInvalidURL           │ 400    │ Invalid URL          │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrUnknownField         │ 400    │ Unkown Field         │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrSingleJson.          │ 400    │ Single JSON object required         │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrInvalidExpiry        │ 400    │ Invalid Expiry       │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrInvalidAlias         │ 400    │ Invalid Alias        │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrInvalidPayload       │ 400    │ Invalid Payload      │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrMaxSize              │ 413    │ Max size payload     │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrAliasTaken           │ 409    │ Alias already in use │
├─────────────────────────┼────────┼──────────────────────┤
│ ErrNotFound, ErrExpired │ 404    │ Alias not found      │
├─────────────────────────┼────────┼──────────────────────┤
│ else                    │ 500    │ Something went wrong │
└─────────────────────────┴────────┴──────────────────────┘
*/

var (
	ErrInvalidPayload = errors.New("Invalid payload")
	ErrUnknownField   = errors.New("Unkown Field")
	ErrSingleJson     = errors.New("Single JSON object required")
	ErrInvalidURL     = errors.New("provide a valid url")
	ErrInvalidAlias   = errors.New("Invalid Alias")
	ErrInvalidExpiry  = errors.New("expiry must be in the future")
	ErrMaxSize        = errors.New("Max Size Payload")
	ErrAliasTaken     = errors.New("alias already in use")
	ErrNotFound       = errors.New("ShortCode not found")
	ErrExpired        = errors.New("ShortCode expired")
	ErrDuplicateEntry = errors.New("Duplicate Entry")
)

type PublicError struct {
	Status int
	Msg    string
	Err    error
}

func (pe *PublicError) Error() string {
	if pe.Err == nil {
		return pe.Msg
	}
	return pe.Err.Error()
}

func (pe *PublicError) Unwrap() error {
	return pe.Err
}
