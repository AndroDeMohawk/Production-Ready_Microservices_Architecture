package part

// TODO: поменять сервис на приват
type service struct {
	repository Repository
	txManager  TxManager
}

func NewService(repository Repository, manager TxManager) *service {
	return &service{repository: repository, txManager: manager}
}
