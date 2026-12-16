package urlshortenerrepo

type Repository struct {
	Map map[string]string
}

func New() *Repository {
	return &Repository{
		Map: make(map[string]string),
	}
}

func (r *Repository) Set(key, value string) bool {
	r.Map[key] = value
	return true
}

func (r *Repository) Get(key string) (string, bool) {
	v, ok := r.Map[key]
	return v, ok
}
