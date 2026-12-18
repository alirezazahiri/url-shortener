package urlshortenersvc

import (
	"context"
	"errors"
	"log"
	"time"
	"url-shortener/internal/domain/click"
	"url-shortener/internal/idgen"
	"url-shortener/internal/repository/urlshortenerrepo"

	"github.com/google/uuid"
)

type Publisher interface {
	Publish(ctx context.Context, event click.Event) error
}

type Service struct {
	repo  urlshortenerrepo.Repository
	idgen idgen.Generator
	pub   Publisher
}

func New(repo urlshortenerrepo.Repository, idgen idgen.Generator, pub Publisher) *Service {
	return &Service{
		repo:  repo,
		idgen: idgen,
		pub:   pub,
	}
}

func (s *Service) Shorten(ctx context.Context, url string, expiry time.Duration) (string, error) {
	id, err := s.idgen.Generate(ctx)
	if err != nil {
		return "", err
	}
	err = s.repo.Save(ctx, id, url, expiry)
	if err != nil {
		return "", errors.New("failed to store url")
	}
	return id, nil
}

func (s *Service) Retrieve(ctx context.Context, code string) (string, error) {
	url, err := s.repo.Find(ctx, code)
	if err != nil {
		return "", errors.New("url not available")
	}

	event := click.Event{
		ID:         uuid.NewString(),
		ShortCode:  code,
		OccurredAt: time.Now(),
		// TODO: visitor-id could be read from the context once we add auth
		VisitorID: "visitor-id",
	}
	if err := s.pub.Publish(ctx, event); err != nil {
		log.Printf("failed to publish event [event: %v]", event)
	}

	return url, nil
}
