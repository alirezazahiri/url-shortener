package urlshortenersvc

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Shorten(url string) (string, error) {
	// TODO: implement me
	return "", nil
}

func (s *Service) Retrieve(code string) (string, error) {
	// TODO: implement me
	return "", nil
}
