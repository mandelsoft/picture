// Package datauri reads and writes data URIs (RFC 2397): files given in
// place, for example images and fonts of resolved descriptions (see
// frontends.Resolve), which are rendered without file system (in the
// browser).
package datauri

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
)

// Prefix starts data URIs.
const Prefix = "data:"

// Is reports whether s is a data URI.
func Is(s string) bool { return strings.HasPrefix(s, Prefix) }

// Decode returns the content and the media type of a data URI.
func Decode(s string) ([]byte, string, error) {
	if !Is(s) {
		return nil, "", fmt.Errorf("no data URI")
	}
	head, body, ok := strings.Cut(s[len(Prefix):], ",")
	if !ok {
		return nil, "", fmt.Errorf("invalid data URI")
	}
	mime := strings.Split(head, ";")[0]
	if strings.HasSuffix(head, ";base64") {
		b, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return nil, "", fmt.Errorf("invalid data URI: %w", err)
		}
		return b, mime, nil
	}
	t, err := url.PathUnescape(body)
	if err != nil {
		return nil, "", fmt.Errorf("invalid data URI: %w", err)
	}
	return []byte(t), mime, nil
}

// Encode returns the data URI of a content (base64).
func Encode(data []byte, mime string) string {
	return Prefix + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
}

// types are the media types of the file extensions of images and fonts.
var types = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".svg": "image/svg+xml",
	".webp": "image/webp",
	".ttf":  "font/ttf", ".otf": "font/otf", ".ttc": "font/collection", ".otc": "font/collection",
	".woff": "font/woff", ".woff2": "font/woff2",
}

// TypeOf returns the media type of a file by its extension ("" if unknown).
func TypeOf(file string) string { return types[strings.ToLower(filepath.Ext(file))] }

// Ext returns the file extension of a media type ("" if unknown).
func Ext(mime string) string {
	for e, t := range types {
		if t == mime && e != ".jpeg" && e != ".otc" {
			return e
		}
	}
	return ""
}
