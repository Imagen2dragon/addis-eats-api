package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Imagen2dragon/addis-eats-api/internal/storage"
)

func encodeSamplePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 200, G: 40, B: 40, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func encodeSampleJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 30, G: 180, B: 60, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

func sampleWebPBytes() []byte {
	// Minimal 30-byte lossy VP8 keyframe container recognized by net/http and x/image/webp.
	return []byte{
		'R', 'I', 'F', 'F', 22, 0, 0, 0, 'W', 'E', 'B', 'P',
		'V', 'P', '8', ' ', 10, 0, 0, 0,
		0x00, 0x00, 0x00, 0x9d, 0x01, 0x2a, 0x02, 0x00, 0x02, 0x00,
	}
}

func pngBombHeaderBytes(w, h uint32) []byte {
	var ihdrData [13]byte
	binary.BigEndian.PutUint32(ihdrData[0:4], w)
	binary.BigEndian.PutUint32(ihdrData[4:8], h)
	ihdrData[8] = 8 // bit depth
	ihdrData[9] = 2 // RGB

	crc := crc32.NewIEEE()
	_, _ = crc.Write([]byte("IHDR"))
	_, _ = crc.Write(ihdrData[:])

	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	_ = binary.Write(&buf, binary.BigEndian, uint32(13))
	buf.Write([]byte("IHDR"))
	buf.Write(ihdrData[:])
	_ = binary.Write(&buf, binary.BigEndian, crc.Sum32())
	return buf.Bytes()
}

func doMultipartUpload(t *testing.T, h http.Handler, path, token, field, filename string, payload []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if field != "" {
		fw, err := mw.CreateFormFile(field, filename)
		if err != nil {
			t.Fatalf("CreateFormFile: %v", err)
		}
		_, _ = fw.Write(payload)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestLocalStorePathTraversalBlocked(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewLocalStore(dir)
	if err != nil {
		t.Fatalf("NewLocalStore: %v", err)
	}

	for _, evil := range []string{"../escape.png", "dishes/../../secret.txt", "/etc/passwd", `..\..\evil.png`, ""} {
		err := store.Save(context.Background(), evil, strings.NewReader("bad"))
		if !errors.Is(err, storage.ErrUnsafePath) {
			t.Errorf("Save(%q) err = %v, want ErrUnsafePath", evil, err)
		}
		rc, err := store.Open(context.Background(), evil)
		if rc != nil {
			_ = rc.Close()
		}
		if !errors.Is(err, storage.ErrUnsafePath) {
			t.Errorf("Open(%q) err = %v, want ErrUnsafePath", evil, err)
		}
		if err := store.Delete(context.Background(), evil); !errors.Is(err, storage.ErrUnsafePath) {
			t.Errorf("Delete(%q) err = %v, want ErrUnsafePath", evil, err)
		}
	}
}

func TestDishImageUploadEvilCasesAndServing(t *testing.T) {
	uploadDir := t.TempDir()
	store, err := storage.NewLocalStore(uploadDir)
	if err != nil {
		t.Fatalf("NewLocalStore: %v", err)
	}

	app := newTestApp(t)
	app.files = store
	app.config.maxUploadBytes = 8 * 1024 // 8 KiB cap for oversized upload check
	h := app.routes()

	rest1Tok := loginAs(t, h, "0933445566", "kategna-pass-123")
	rest2Tok := loginAs(t, h, "0955667788", "yod-pass-123")
	cust1Tok := loginAs(t, h, "0911223344", "almaz-pass-123")

	validPNG := encodeSamplePNG(t, 4, 4)

	// 1. Missing image before upload -> 404.
	if rr := doJSON(h, http.MethodGet, "/v1/dishes/d1/image", "", nil); rr.Code != http.StatusNotFound {
		t.Fatalf("GET unattached image got %d, want 404", rr.Code)
	}

	// 2. Customer forbidden -> 403.
	if rr := doMultipartUpload(t, h, "/v1/dishes/d1/image", cust1Tok, "image", "dish.png", validPNG); rr.Code != http.StatusForbidden {
		t.Fatalf("customer upload got %d, want 403", rr.Code)
	}

	// 3. Different restaurant uploading to d1 -> 404 (BOLA).
	if rr := doMultipartUpload(t, h, "/v1/dishes/d1/image", rest2Tok, "image", "dish.png", validPNG); rr.Code != http.StatusNotFound {
		t.Fatalf("rest2 upload to rest1 dish got %d, want 404", rr.Code)
	}

	// 4. Spoofed HTML disguised as .png -> 422.
	evilHTML := []byte("<html><body><script>alert(1)</script></body></html>")
	if rr := doMultipartUpload(t, h, "/v1/dishes/d1/image", rest1Tok, "image", "evil.png", evilHTML); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("spoofed HTML got %d, want 422", rr.Code)
	}

	// 5. SVG disguised as .png -> 422 (strictly rejected).
	evilSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if rr := doMultipartUpload(t, h, "/v1/dishes/d1/image", rest1Tok, "image", "evil.png", evilSVG); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("SVG upload got %d, want 422", rr.Code)
	}

	// 6. Image bomb (>4000x4000) -> 422.
	bombPNG := pngBombHeaderBytes(5000, 5000)
	if rr := doMultipartUpload(t, h, "/v1/dishes/d1/image", rest1Tok, "image", "bomb.png", bombPNG); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("5000x5000 PNG bomb got %d, want 422", rr.Code)
	}

	// 7. Missing image field -> 422.
	if rr := doMultipartUpload(t, h, "/v1/dishes/d1/image", rest1Tok, "", "", nil); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing image field got %d, want 422", rr.Code)
	}

	// 8. Oversized multipart body (> maxUploadBytes) -> 413.
	tooBig := bytes.Repeat([]byte("A"), 16*1024)
	if rr := doMultipartUpload(t, h, "/v1/dishes/d1/image", rest1Tok, "image", "big.png", tooBig); rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized upload got %d, want 413", rr.Code)
	}

	// 9. Valid PNG with path-traversal client filename -> 200, safely sharded key, image_url returned.
	up1 := doMultipartUpload(t, h, "/v1/dishes/d1/image", rest1Tok, "image", "../../pwned.exe", validPNG)
	if up1.Code != http.StatusOK {
		t.Fatalf("valid PNG upload got %d: %s", up1.Code, up1.Body.String())
	}
	var dishResp DishResponse
	_ = json.Unmarshal(up1.Body.Bytes(), &dishResp)
	if dishResp.Data.ImageURL != "/v1/dishes/d1/image" {
		t.Fatalf("image_url = %q, want /v1/dishes/d1/image", dishResp.Data.ImageURL)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(uploadDir), "pwned.exe")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("client filename traversal occurred on disk!")
	}
	d1, _ := app.dishes.ByID("d1")
	firstKey := d1.ImageKey

	// Public GET /v1/dishes/d1/image serves bytes with image/png + nosniff + cache headers.
	getImg := doJSON(h, http.MethodGet, "/v1/dishes/d1/image", "", nil)
	if getImg.Code != http.StatusOK {
		t.Fatalf("GET /v1/dishes/d1/image got %d", getImg.Code)
	}
	if getImg.Header().Get("Content-Type") != "image/png" ||
		getImg.Header().Get("X-Content-Type-Options") != "nosniff" ||
		getImg.Header().Get("Cache-Control") != "public, max-age=86400" {
		t.Errorf("unexpected image response headers: %v", getImg.Header())
	}
	if !bytes.Equal(getImg.Body.Bytes(), validPNG) {
		t.Errorf("served image bytes differ from uploaded PNG")
	}

	// 10. Valid WebP upload replaces PNG and deletes superseded file on disk.
	webpData := sampleWebPBytes()
	upWebP := doMultipartUpload(t, h, "/v1/dishes/d1/image", rest1Tok, "image", "dish.webp", webpData)
	if upWebP.Code != http.StatusOK {
		t.Fatalf("valid WebP upload got %d: %s", upWebP.Code, upWebP.Body.String())
	}
	if _, err := store.Open(context.Background(), firstKey); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("superseded image %q still exists in store: err=%v", firstKey, err)
	}

	// 11. Valid JPEG upload works too and serves image/jpeg.
	jpegData := encodeSampleJPEG(t, 4, 4)
	upJPEG := doMultipartUpload(t, h, "/v1/dishes/d2/image", rest1Tok, "image", "shiro.jpg", jpegData)
	if upJPEG.Code != http.StatusOK {
		t.Fatalf("valid JPEG upload got %d: %s", upJPEG.Code, upJPEG.Body.String())
	}
	getJPEG := doJSON(h, http.MethodGet, "/v1/dishes/d2/image", "", nil)
	if getJPEG.Header().Get("Content-Type") != "image/jpeg" {
		t.Errorf("JPEG Content-Type = %q, want image/jpeg", getJPEG.Header().Get("Content-Type"))
	}
}
