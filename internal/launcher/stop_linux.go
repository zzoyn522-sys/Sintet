package launcher

import (
	"context"
	"errors"
)

func (s *Service) CloseGame(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state := s.State(); state.Busy || state.Running {
		return errors.New("Закройте Minecraft перед сменой сборки")
	}
	return nil
}
