package upload

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"

	"github.com/Imagen2dragon/addis-eats-api/internal/validator"
	_ "golang.org/x/image/webp"
)

// MaxImageDimension caps decoded image width and height to block pixel/decompression bombs.
const MaxImageDimension = 4000

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// ValidatedImage describes a verified image ready for storage.
type ValidatedImage struct {
	Key         string
	ContentType string
	Extension   string
	Width       int
	Height      int
	Size        int64
}

// ValidateAndPrepareImage sniffs magic bytes, verifies an allowlisted image type (JPEG/PNG/WebP),
// checks decoded image dimensions without reading full pixels, rewinds file, and mints a random sharded storage key.
// Client-supplied filenames are intentionally ignored.
func ValidateAndPrepareImage(file io.ReadSeeker) (ValidatedImage, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return ValidatedImage{}, fmt.Errorf("rewind upload before sniff: %w", err)
	}

	var head [512]byte
	n, err := io.ReadFull(file, head[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return ValidatedImage{}, fmt.Errorf("read image header: %w", err)
	}
	if n == 0 {
		return ValidatedImage{}, &validator.Error{Fields: map[string]string{
			"image": "must not be empty",
		}}
	}

	contentType := http.DetectContentType(head[:n])
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		return ValidatedImage{}, &validator.Error{Fields: map[string]string{
			"image": "must be a JPEG, PNG, or WebP image",
		}}
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return ValidatedImage{}, fmt.Errorf("rewind upload before decode: %w", err)
	}

	cfg, _, err := image.DecodeConfig(file)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return ValidatedImage{}, &validator.Error{Fields: map[string]string{
			"image": "must be a valid, readable image",
		}}
	}
	if cfg.Width > MaxImageDimension || cfg.Height > MaxImageDimension {
		return ValidatedImage{}, &validator.Error{Fields: map[string]string{
			"image": fmt.Sprintf("dimensions must not exceed %dx%d pixels", MaxImageDimension, MaxImageDimension),
		}}
	}

	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return ValidatedImage{}, fmt.Errorf("measure upload size: %w", err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return ValidatedImage{}, fmt.Errorf("rewind upload before storage save: %w", err)
	}

	var randBytes [16]byte
	if _, err := rand.Read(randBytes[:]); err != nil {
		return ValidatedImage{}, fmt.Errorf("generate upload key: %w", err)
	}
	rawHex := hex.EncodeToString(randBytes[:])
	key := fmt.Sprintf("dishes/%s/%s%s", rawHex[:2], rawHex, ext)

	return ValidatedImage{
		Key:         key,
		ContentType: contentType,
		Extension:   ext,
		Width:       cfg.Width,
		Height:      cfg.Height,
		Size:        size,
	}, nil
}
