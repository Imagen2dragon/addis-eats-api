package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

var errInvalidID = errors.New("invalid id parameter")

type envelope map[string]any

func writeJSON(w http.ResponseWriter, status int, data envelope) {
	b, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "encoding failure", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

func writeCacheableJSON(w http.ResponseWriter, r *http.Request, data envelope, cacheControl string) {
	b, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "encoding failure", http.StatusInternalServerError)
		return
	}

	sum := sha256.Sum256(b)
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`

	w.Header().Set("Cache-Control", cacheControl)
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

// readJSON decodes a single JSON object bounded to 1 MiB and rejects unknown fields.
// On error it writes 413 (body too large) or 400 (malformed JSON) and returns false.
func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			app.payloadTooLarge(w)
			return false
		}
		app.badRequest(w, "malformed JSON body")
		return false
	}
	return true
}

func isAlnum(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func readID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if id == "" || len(id) > 32 {
		return "", errInvalidID
	}
	for _, c := range id {
		if !isAlnum(c) && c != '-' {
			return "", errInvalidID
		}
	}
	return id, nil
}

func readString(qs url.Values, key, def string) string {
	if v := qs.Get(key); v != "" {
		return v
	}
	return def
}

func readBool(qs url.Values, key string) (bool, bool) {
	v := qs.Get(key)
	if v == "" {
		return false, false
	}
	b, err := strconv.ParseBool(v)
	return b, err == nil
}

func readInt(qs url.Values, key string, def int) (int, error) {
	v := qs.Get(key)
	if v == "" {
		return def, nil
	}
	return strconv.Atoi(v)
}

func readCSV(qs url.Values, key string, def []string) []string {
	v := qs.Get(key)
	if v == "" {
		return def
	}
	return strings.Split(v, ",")
}

func readSort(qs url.Values, key, def string, allowed ...string) (string, bool) {
	v := readString(qs, key, def)
	return v, slices.Contains(allowed, v)
}
