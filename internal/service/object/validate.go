package object

import (
	"errors"
	"regexp"
	"uuid"
)

var hashRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

func validateKey(key string) error {
	if _, err := uuid.Parse(key); err != nil {
		return errors.New("invalid key")
	}
	return nil
}

func validateHash(hash string) error {
	if !hashRe.MatchString(hash) {
		return errors.New("invalid hash format")
	}
	return nil
}
