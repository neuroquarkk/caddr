package ref

import (
	"errors"
	"regexp"
	"uuid"
)

var nameRe = regexp.MustCompile(
	`^[a-z0-9][a-z0-9._-]*(/[a-z0-9][a-z0-9._-]*)*$`,
)

func validateRefName(name string) error {
	if len(name) > 255 || !nameRe.MatchString(name) {
		return errors.New("invalid name ref")
	}
	return nil
}

func validateKey(key string) error {
	if _, err := uuid.Parse(key); err != nil {
		return errors.New("invalid key")
	}
	return nil
}
