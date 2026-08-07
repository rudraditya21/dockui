package container

import "github.com/rudraditya21/dockui/internal/types"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) List() ([]types.Container, string) {
	return s.containers()
}
