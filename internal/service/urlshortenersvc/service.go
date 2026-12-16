package urlshortenersvc

import (
	"context"
	"errors"
	"url-shortener/internal/idgen"
	"url-shortener/internal/repository/urlshortenerrepo"
)

type Service struct {
	repo  *urlshortenerrepo.Repository
	idgen idgen.Generator
}

func New(repo *urlshortenerrepo.Repository, idgen idgen.Generator) *Service {
	return &Service{
		repo:  repo,
		idgen: idgen,
	}
}

func (s *Service) Shorten(ctx context.Context, url string) (string, error) {
	id, err := s.idgen.Generate(ctx)
	if err != nil {
		return "", err
	}
	ok := s.repo.Set(id, url)
	if !ok {
		return "", errors.New("failed to store url")
	}
	return id, nil
}

func (s *Service) Retrieve(ctx context.Context, code string) (string, error) {
	url, ok := s.repo.Get(code)
	if !ok {
		return "", errors.New("url not available")
	}
	return url, nil
}
