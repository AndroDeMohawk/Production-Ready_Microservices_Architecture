package assembly

type service struct {
	Producer Producer
}

func NewService(producer Producer) *service {
	return &service{Producer: producer}
}
