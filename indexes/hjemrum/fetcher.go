package hjemrum

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/3timeslazy/nix-search-tv/indexer"
	"github.com/3timeslazy/nix-search-tv/indexes/readutil"
)

// optionsURL must point at an options.json produced by nixosOptionsDoc
// (see hjem-rum-options.nix). Host it e.g. as a GitHub release asset.
const optionsURL = "https://github.com/TeaJhay/nix-search-tv/releases/latest/download/hjem-rum-options.json"

const sourceBase = "https://github.com/snugnug/hjem-rum/blob/main/"

var (
	userPrefix = regexp.MustCompile(`^<[^>]+>\.`)
	storePath  = regexp.MustCompile(`^/nix/store/[^/]+-source/`)
)

type Fetcher struct{}

func (Fetcher) GetLatestRelease(_ context.Context, _ indexer.IndexMetadata) (string, error) {
	return time.Now().String(), nil
}

// rawOption mirrors one entry of nixosOptionsDoc's options.json.
type rawOption struct {
	Declarations []string        `json:"declarations"`
	Default      json.RawMessage `json:"default"`
	Description  json.RawMessage `json:"description"`
	Example      json.RawMessage `json:"example"`
	Type         string          `json:"type"`
}

// text renders a value that is either a plain string, a
// {"_type": ..., "text": ...} wrapper, or any other JSON value.
func text(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var wrapped struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &wrapped) == nil && wrapped.Text != "" {
		return wrapped.Text
	}
	return string(raw)
}

func (Fetcher) DownloadRelease(ctx context.Context, release string) (io.ReadCloser, error) {
	var body io.ReadCloser

	if _, path, ok := strings.Cut(release, "file://"); ok {
		f, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("open options.json: %w", err)
		}
		body = f
	} else {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, optionsURL, nil)
		if err != nil {
			return nil, fmt.Errorf("new request: %w", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("download options.json: %w", err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("download options.json: status %s", resp.Status)
		}
		body = resp.Body
	}
	defer body.Close()

	var raw map[string]rawOption
	if err := json.NewDecoder(body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode options.json: %w", err)
	}

	pkgs := make(map[string]Package, len(raw))
	for name, opt := range raw {
		// Hjem defines these under hjem.users.<name>, so the keys come out
		// as "<username>.rum...". Strip the prefix: the real option is
		// "rum...", and "<" / ">" also break shell quoting in previews.
		name = userPrefix.ReplaceAllString(name, "")

		declaredBy := ""
		if len(opt.Declarations) > 0 {
			declaredBy = sourceBase + storePath.ReplaceAllString(opt.Declarations[0], "")
		}

		pkgs[name] = Package{
			Package:     indexer.Package{Name: name},
			Example:     text(opt.Example),
			Type:        opt.Type,
			Description: text(opt.Description),
			Default:     text(opt.Default),
			DeclaredBy:  declaredBy,
		}
	}

	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(pkgs); err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}

	return readutil.PackagesWrapper(io.NopCloser(buf)), nil
}
