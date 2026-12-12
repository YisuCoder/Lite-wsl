package mirror

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func digest(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func testConfig(urls ...string) Config {
	c := Defaults()
	c.Sources = nil
	for i, u := range urls {
		c.Sources = append(c.Sources, Source{ID: fmt.Sprint(i), Name: fmt.Sprintf("source-%d", i), URL: u, Enabled: true})
	}
	return c
}

func TestProbeConcurrentPartialFailureAndRangeLimit(t *testing.T) {
	var active, peak atomic.Int32
	var ranged atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := active.Add(1)
		defer active.Add(-1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		if r.Header.Get("Range") == "bytes=0-262143" {
			ranged.Add(1)
		}
		if r.URL.Path == "/timeout" {
			<-r.Context().Done()
			return
		}
		time.Sleep(15 * time.Millisecond)
		if r.URL.Path == "/missing" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.URL.Path == "/html" {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<html>challenge</html>")
			return
		}
		// Deliberately ignore Range: the client must still read only its sample.
		w.Header().Set("Content-Length", "1048576")
		w.Write(make([]byte, 1<<20))
	}))
	defer server.Close()
	d := New(server.Client())
	d.ProbeTimeout = 100 * time.Millisecond
	c := testConfig(server.URL+"/ok", server.URL+"/missing", server.URL+"/timeout", server.URL+"/html")
	results := d.Probe(context.Background(), c.Sources, nil)
	if len(results) != 4 || len(Rank(results)) != 1 || peak.Load() < 2 || ranged.Load() != 4 {
		t.Fatalf("probe results=%+v concurrency=%d ranges=%d", results, peak.Load(), ranged.Load())
	}
	if Rank(results)[0].Size != 1<<20 {
		t.Fatal("full size should use Content-Length when Range is ignored")
	}
}

func TestRankUsesThroughputAndLatency(t *testing.T) {
	results := []Result{
		{Source: Source{ID: "low-latency-slow"}, Latency: time.Millisecond, BytesPerSecond: 1000, Size: 1 << 20},
		{Source: Source{ID: "fast"}, Latency: 100 * time.Millisecond, BytesPerSecond: 1 << 20, Size: 1 << 20},
		{Source: Source{ID: "failed"}, BytesPerSecond: 100 << 20, Error: "HTTP 403"},
	}
	ranked := Rank(results)
	if len(ranked) != 2 || ranked[0].Source.ID != "fast" || results[0].Source.ID != "low-latency-slow" {
		t.Fatalf("ranking=%+v", ranked)
	}
}

func TestDownloadFallbackChecksumProgressAndRedirect(t *testing.T) {
	payload := []byte(strings.Repeat("verified rootfs bytes", 4000))
	var visitsMu sync.Mutex
	var visits []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visitsMu.Lock()
		visits = append(visits, r.URL.Path)
		visitsMu.Unlock()
		switch r.URL.Path {
		case "/bad":
			w.Write([]byte("corrupt"))
		case "/redirect":
			http.Redirect(w, r, "/good", http.StatusFound)
		default:
			w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
			w.Write(payload)
		}
	}))
	defer server.Close()
	c := testConfig(server.URL+"/bad", server.URL+"/redirect")
	results := []Result{{Source: c.Sources[0], BytesPerSecond: 1000}, {Source: c.Sources[1], BytesPerSecond: 500}}
	dir := t.TempDir()
	var updates []Progress
	path, err := New(server.Client()).Download(context.Background(), results, digest(payload), dir, func(p Progress) { updates = append(updates, p) })
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(payload) {
		t.Fatal("download did not contain verified bytes")
	}
	if _, err := os.Stat(filepath.Join(dir, "rootfs-1.tar.gz")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed partial file not removed")
	}
	fallback, complete := false, false
	for _, p := range updates {
		fallback = fallback || p.Phase == "fallback" && strings.Contains(p.Message, "SHA-256 mismatch")
		complete = complete || p.Phase == "verified" && p.Attempt == 2 && p.Done == int64(len(payload)) && p.Total == p.Done
	}
	if !fallback || !complete || strings.Join(visits, ",") != "/bad,/redirect,/good" {
		t.Fatalf("fallback=%v complete=%v visits=%v", fallback, complete, visits)
	}
}

func TestUnknownLengthAndCanceledDownloadCleanPartials(t *testing.T) {
	payload := []byte("unknown-length image")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		if r.URL.Path == "/stall" {
			<-r.Context().Done()
			return
		}
		w.Write(payload)
	}))
	defer server.Close()
	d := New(server.Client())
	result := Result{Source: testConfig(server.URL).Sources[0], BytesPerSecond: 1}
	var sawUnknown bool
	_, err := d.Download(context.Background(), []Result{result}, digest(payload), t.TempDir(), func(p Progress) {
		if p.Phase == "downloading" && p.Done > 0 && p.Total <= 0 {
			sawUnknown = true
		}
	})
	if err != nil || !sawUnknown {
		t.Fatalf("unknown size must not become a fake percentage: %v %v", err, sawUnknown)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	result.Source.URL = server.URL + "/stall"
	dir := t.TempDir()
	_, err = d.Download(ctx, []Result{result}, digest(payload), dir, nil)
	files, _ := os.ReadDir(dir)
	if !errors.Is(err, context.DeadlineExceeded) || len(files) != 0 {
		t.Fatalf("canceled download leaked files: %v %v", err, files)
	}
}

func TestImportFailureNeverRetriesAndCancellationKeepsInput(t *testing.T) {
	payload := []byte(strings.Repeat("rootfs", 1000))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	}))
	defer server.Close()
	config := testConfig(server.URL+"/a", server.URL+"/b")
	config.SHA256 = digest(payload)
	d := New(server.Client())
	parent := t.TempDir()
	calls := 0
	err := d.Install(context.Background(), config, parent, func(context.Context, string) error { calls++; return errors.New("partial VHD exists") }, nil, nil)
	files, _ := os.ReadDir(parent)
	if calls != 1 || err == nil || !strings.Contains(err.Error(), "not retrying") || len(files) != 0 {
		t.Fatalf("calls=%d err=%v files=%v", calls, err, files)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var kept string
	err = d.Install(ctx, config, parent, func(_ context.Context, path string) error {
		kept = path
		cancel()
		return ctx.Err()
	}, nil, nil)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), kept) {
		t.Fatalf("ambiguous import cancellation must report preserved archive: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatal("WSL may still need the archive; do not remove it")
	}
}

func TestConfigPersistenceAndValidation(t *testing.T) {
	config := Defaults()
	path := filepath.Join(t.TempDir(), "mirrors.json")
	if err := Save(path, config); err != nil {
		t.Fatal(err)
	}
	config.Sources[0].Enabled = false
	if err := Save(path, config); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	backup, backupErr := Load(path + ".bak")
	if err != nil || backupErr != nil || loaded.Sources[0].Enabled || !backup.Sources[0].Enabled {
		t.Fatalf("saved configuration or backup failed: %v %v", err, backupErr)
	}
	config.Sources[0].URL = "file:///etc/passwd"
	if config.Validate() == nil {
		t.Fatal("file URL must be rejected")
	}
	config = Defaults()
	config.SHA256 = "missing"
	if config.Validate() == nil {
		t.Fatal("unverified rootfs download must be rejected")
	}
}
