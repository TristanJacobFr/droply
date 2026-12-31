package files

type Service struct {
	repository Repository
	storage    Storage
	policy     Policy
}

func NewService(repository Repository, storage Storage, policy Policy) *Service {
	return &Service{repository: repository, storage: storage, policy: policy}
}
