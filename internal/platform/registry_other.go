//go:build !windows

package platform

type Registration struct{ Name, ID, Path string }

func Registrations() ([]Registration, error) { return nil, nil }
