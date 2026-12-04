package main

import "time"

type RequestPayload struct {
	OrginalURL string    `json:"url"`
	Alias      string    `json:"alias"`
	ExpireBy   time.Time `json:"expireBy"`
}

type URLShortenResponse struct {
	ShortURL   string    `json:"shortUrl"`
	ShortCode  string    `json:"shortCode"`
	OrginalURL string    `json:"url"`
	ExpireAt   time.Time `json:"expireAt"`
	CreatedAt  time.Time `json:"createdAt"`
}
type ResponsePayload struct {
	Error   bool               `json:"error"`
	Message string             `json:"message"`
	Data    URLShortenResponse `json:"data,omitempty"`
}
