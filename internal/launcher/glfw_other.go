//go:build !linux

package launcher

func (*Service) prepareGLFW(Receipt, []string) (string, func(), error) {
	return "", nil, nil
}
