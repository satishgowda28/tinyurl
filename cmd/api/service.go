package main

type URLShortnerService struct {
	Repo *URLShortRepository
}

func NewShortnerService(repo *URLShortRepository) *URLShortnerService {
	return &URLShortnerService{
		Repo: repo,
	}
}

func (sr *URLShortnerService) shortenService() {}
