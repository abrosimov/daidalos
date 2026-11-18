package supply

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
)

type source struct {
	kind string
	url  string
}

func (s source) String() string {
	return s.kind + " " + s.url
}

// readOrder follows D-023 and D-030: upstream, then the mirror, for an
// immutable release; the mirror for a build under a moving tag, whose
// upstream bytes do not stay; upstream alone while the pin names no mirror.
func readOrder(pin *pinsv0.Pin, a *pinsv0.Artefact) []source {
	upstream := source{kind: "upstream", url: a.GetUrl()}
	if a.GetMirrorUrl() == "" {
		return []source{upstream}
	}
	mirror := source{kind: "mirror", url: a.GetMirrorUrl()}
	if pin.GetBuild().GetMovingTag() != "" {
		return []source{mirror, upstream}
	}
	return []source{upstream, mirror}
}

// The mirror of a moving-tag build gives way only while it lacks the file, as
// before the owner uploads it; other bytes from it are refused.
func fallsBack(first source, err error) bool {
	if first.kind == "upstream" {
		return true
	}
	var status *unexpectedStatusError
	return errors.As(err, &status) && status.code == http.StatusNotFound
}

type sourceFailure struct {
	source source
	err    error
}

func (f sourceFailure) reason() string {
	var rejected *ArtefactRejectedError
	if errors.As(f.err, &rejected) {
		return fmt.Sprintf("%s has sha256 %s", rejected.URL, rejected.Got)
	}
	return f.err.Error()
}

type unexpectedStatusError struct {
	url    string
	status string
	code   int
}

func (e *unexpectedStatusError) Error() string {
	return fmt.Sprintf("downloading %s: %s", e.url, e.status)
}

func download(ctx context.Context, client *http.Client, rawURL string, w io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("building the request for %s: %w", rawURL, err)
	}
	req.Header.Set("User-Agent", "daidalos-supply")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("downloading %s: %w", rawURL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return &unexpectedStatusError{url: rawURL, status: resp.Status, code: resp.StatusCode}
	}
	if _, err := io.Copy(w, resp.Body); err != nil {
		return fmt.Errorf("downloading %s: %w", rawURL, err)
	}
	return nil
}

// writeTemp writes what fill produces to a new file in dir and returns the
// file's path and sha256; the file is removed when fill fails.
func writeTemp(dir, pattern string, fill func(io.Writer) error) (string, string, error) {
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", "", fmt.Errorf("creating a file in %s: %w", dir, err)
	}
	h := sha256.New()
	err = fill(io.MultiWriter(f, h))
	if closeErr := f.Close(); err == nil && closeErr != nil {
		err = fmt.Errorf("closing %s: %w", f.Name(), closeErr)
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", "", err
	}
	return f.Name(), hex.EncodeToString(h.Sum(nil)), nil
}
