//go:build !darwin

package client

import "context"

func (s *Service) installUpdate() error {
	return s.call(context.Background(), "InstallUpdate", nil)
}
