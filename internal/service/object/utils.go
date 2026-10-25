package object

import (
	"errors"
	"mime"
	"net/http"
)

func resolveContentType(declared string, first []byte) (string, error) {
	if declared == "" {
		declared = http.DetectContentType(first)
	}
	mt, _, err := mime.ParseMediaType(declared)
	if err != nil {
		return "", errors.New("invalid content type")
	}
	return mt, nil
}

func normalizeContentType(declared string) (string, error) {
	mt, _, err := mime.ParseMediaType(declared)
	if err != nil {
		return "", errors.New("invalid content type")
	}
	return mt, nil
}
