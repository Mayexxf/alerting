package services

type Data struct {
	ServiceName string
	Balance     float64
	Status      int // 0 OK, 1 - Недостаточно средств
}

type Service interface {
	Name() string
	Fetch() (Data, error)
}
