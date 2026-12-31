//go:build !cgo

package identity

func systemKey(id, value string) (string, error) { return secretToolKey(id, value) }
