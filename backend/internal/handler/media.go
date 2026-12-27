package handler

import (
	"bufio"
	"bytes"
	cryptorand "crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/labstack/echo/v4"
)

const (
	maxImage = 5 << 20
	maxAudio = 25 << 20
)

// What an upload may be, by extension. Names are made here, never taken from the client.
var mediaTypes = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp",
	".mp3": "audio/mpeg", ".ogg": "audio/ogg", ".wav": "audio/wav", ".m4a": "audio/mp4",
}

var (
	mediaName = regexp.MustCompile(`^[a-f0-9]{32}(\.[a-z0-9]{3,4})$`)
	mediaURL  = regexp.MustCompile(`^/api/media/[a-f0-9]{32}\.(png|jpg|gif|webp)$`)
)

// MediaHandler keeps question images and audio as plain files: on a small VM they stream from
// disk without passing through the database, and pages work on a school network without internet.
type MediaHandler struct {
	dir string
}

func NewMediaHandler(dir string) *MediaHandler {
	return &MediaHandler{dir: dir}
}

// sniff decides by content; the file name and the declared type can lie.
func sniff(head []byte) (ext string, limit int64) {
	switch http.DetectContentType(head) {
	case "image/png":
		return ".png", maxImage
	case "image/jpeg":
		return ".jpg", maxImage
	case "image/gif":
		return ".gif", maxImage
	case "image/webp":
		return ".webp", maxImage
	case "audio/mpeg":
		return ".mp3", maxAudio
	case "application/ogg":
		return ".ogg", maxAudio
	case "audio/wave":
		return ".wav", maxAudio
	}
	switch {
	case len(head) > 12 && bytes.Equal(head[4:11], []byte("ftypM4A")):
		return ".m4a", maxAudio
	case len(head) > 2 && head[0] == 0xFF && head[1]&0xE0 == 0xE0: // MP3 without an ID3 tag
		return ".mp3", maxAudio
	}
	return "", 0
}

// POST /api/v1/media stores the raw request body and returns its address.
func (h *MediaHandler) Upload(c echo.Context) error {
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }
	body := bufio.NewReader(c.Request().Body)
	head, _ := body.Peek(512)
	ext, limit := sniff(head)
	if ext == "" {
		return echo.NewHTTPError(http.StatusUnsupportedMediaType, "berkas harus gambar PNG, JPG, GIF, WebP atau audio MP3, OGG, WAV, M4A")
	}
	random := make([]byte, 16)
	if _, err := cryptorand.Read(random); err != nil {
		return fail(err)
	}
	if err := os.MkdirAll(h.dir, 0o755); err != nil {
		return fail(err)
	}
	name := hex.EncodeToString(random) + ext
	path := filepath.Join(h.dir, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fail(err)
	}
	size, err := io.Copy(file, io.LimitReader(body, limit+1))
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil || size > limit {
		_ = os.Remove(path)
	}
	if err != nil {
		return fail(err)
	}
	if size > limit {
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "berkas terlalu besar: gambar maksimal 5 MB, audio maksimal 25 MB")
	}
	return c.JSON(http.StatusCreated, map[string]string{"url": "/api/media/" + name})
}

// GET /api/media/:name needs no login, since <img> and <audio> cannot send a token.
// The 128-bit random name is what keeps a file private.
func (h *MediaHandler) Serve(c echo.Context) error {
	match := mediaName.FindStringSubmatch(c.Param("name"))
	if match == nil || mediaTypes[match[1]] == "" {
		return echo.ErrNotFound
	}
	file, err := os.Open(filepath.Join(h.dir, match[0]))
	if err != nil {
		return echo.ErrNotFound
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return echo.ErrNotFound
	}
	header := c.Response().Header()
	header.Set("Content-Type", mediaTypes[match[1]])
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(c.Response(), c.Request(), match[0], info.ModTime(), file)
	return nil
}
