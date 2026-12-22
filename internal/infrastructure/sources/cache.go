package sources

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"remarkablepro-common/infrastructure/atomic"
)

// Cached keeps every good answer to a request in a folder, so making the guide
// again after a change to the list asks only for what is new. Deleting the
// folder asks for everything afresh.
type Cached struct {
	Folder string
	Next   http.RoundTripper
}

// RoundTrip answers req from the folder, else through Next.
func (c Cached) RoundTrip(req *http.Request) (*http.Response, error) {
	sum := sha256.Sum256([]byte(req.URL.String()))
	path := filepath.Join(c.Folder, hex.EncodeToString(sum[:]))
	if kept, err := os.ReadFile(path); err == nil {
		// The first line is the kind of answer, the rest its body.
		r := bufio.NewReader(bytes.NewReader(kept))
		kind, _ := r.ReadString('\n')
		return answer(req, strings.TrimSpace(kind), r), nil
	}
	resp, err := c.Next.RoundTrip(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return resp, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	kind := resp.Header.Get("Content-Type")
	if err := atomic.Write(path, append([]byte(kind+"\n"), body...)); err != nil {
		return nil, err
	}
	return answer(req, kind, bytes.NewReader(body)), nil
}

func answer(req *http.Request, kind string, body io.Reader) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK, Status: http.StatusText(http.StatusOK),
		Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(body), Request: req,
	}
}
