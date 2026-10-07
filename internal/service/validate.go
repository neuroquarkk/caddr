package service

import (
	"errors"
	"uuid"
)

func validateKey(key string) error {
	if _, err := uuid.Parse(key); err != nil {
		return errors.New("invalid key")
	}
	return nil
}
