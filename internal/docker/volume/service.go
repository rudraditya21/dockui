package volume

import "github.com/rudraditya21/dockui/internal/types"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) List() ([]types.Volume, string) {
	return s.volumes()
}
