package main

import (
	"mime"
	"path/filepath"
)

var preferredExt = map[string]string{
	"image/jpeg": ".jpg",
	"text/plain": ".txt",
}

func withExt(out, ct string) string {
	if filepath.Ext(out) != "" {
		return out
	}
	if ext, ok := preferredExt[ct]; ok {
		return out + ext
	}
	if exts, _ := mime.ExtensionsByType(ct); len(exts) > 0 {
		return out + exts[0]
	}
	return out
}
