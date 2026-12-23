package main

import "time"

type ClnPayload struct {
	OrginalURL string `json:"url"`
	Alias      string `json:"alias"`
	ExpireBy   string `json:"expireBy"`
}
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
	// CreatedAt  time.Time `json:"createdAt"`
}
type ResponsePayload struct {
	Error   bool               `json:"error"`
	Message string             `json:"message"`
	Data    URLShortenResponse `json:"data,omitzero"`
}

type EventData struct {
	ShortCode string
	IpAddress string
	UserAgent string
	Referrer  string
	Country   string
	City      string
}
