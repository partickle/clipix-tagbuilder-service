package config

import "fmt"

func ErrInvalidEnv(name string) error {
	return fmt.Errorf("invalid value for %s", name)
}
