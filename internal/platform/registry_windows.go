package platform

import (
	"errors"
	"golang.org/x/sys/windows/registry"
)

type Registration struct{ Name, ID, Path string }

func Registrations() ([]Registration, error) {
	k, e := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Lxss`, registry.READ)
	if errors.Is(e, registry.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer k.Close()
	names, e := k.ReadSubKeyNames(-1)
	if e != nil {
		return nil, e
	}
	var result []Registration
	for _, id := range names {
		s, e := registry.OpenKey(k, id, registry.READ)
		if e != nil {
			return nil, e
		}
		name, _, ne := s.GetStringValue("DistributionName")
		path, _, pe := s.GetStringValue("BasePath")
		s.Close()
		if ne != nil {
			return nil, ne
		}
		if pe != nil {
			return nil, pe
		}
		result = append(result, Registration{name, id, path})
	}
	return result, nil
}
