package urlshortenersvc

import (
	"context"
	"errors"
	"fmt"
	"url-shortener/internal/config"
	"url-shortener/internal/idgen"
	"url-shortener/internal/repository/urlshortenerrepo"
)

type Service struct {
	repo  *urlshortenerrepo.Repository
	cfg   *config.KMSConfig
	idgen idgen.Generator
}

func New(repo *urlshortenerrepo.Repository, cfg *config.KMSConfig) *Service {
	perm, err := idgen.NewFF1Permutation([]byte(cfg.Secret), []byte(cfg.Tweak))
	if err != nil {
		fmt.Println(err)
		panic("cannot create urlshortener service")
	}
	allocator := idgen.NewMemoryAllocator(0, 99999)
	codec := idgen.NewBase62Codec()
	idgen := idgen.NewGenerator(allocator, codec, perm)
	return &Service{
		repo:  repo,
		cfg:   cfg,
		idgen: idgen,
	}
}

func (s *Service) Shorten(url string) (string, error) {
	ctx := context.Background()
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

func (s *Service) Retrieve(code string) (string, error) {
	url, ok := s.repo.Get(code)
	if !ok {
		return "", errors.New("url not available")
	}
	return url, nil
}
