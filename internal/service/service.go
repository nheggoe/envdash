package service

type Service interface {
	Status() (int, error)
}
