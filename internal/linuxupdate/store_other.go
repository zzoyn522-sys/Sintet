//go:build !linux

package linuxupdate

import "io"

type Store struct{ root string }

func OpenStore(string, string) (*Store, error)                        { return nil, ErrUnsupported }
func (s *Store) Current() (string, error)                             { return "", ErrUnsupported }
func (s *Store) CanRollback() bool                                    { return false }
func (s *Store) activate(io.Reader, string, bool, func() error) error { return ErrUnsupported }
func (s *Store) Rollback() error                                      { return ErrUnsupported }
