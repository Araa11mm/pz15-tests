package service

type Service struct {
	repo UserRepo
}

// New requires a non-nil UserRepo. The implementation can be a DB repo or a test double.
func New(repo UserRepo) *Service { return &Service{repo: repo} }

// FindIDByEmail passes email unchanged to the repository.
// It returns the found user's ID, or zero and the repository error.
func (s *Service) FindIDByEmail(email string) (int64, error) {
	u, err := s.repo.ByEmail(email)
	if err != nil {
		return 0, err
	}
	return u.ID, nil
}
