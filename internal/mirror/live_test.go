package mirror

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
)

// Explicitly opt in: ordinary tests use httptest and never access public mirrors.
func TestLiveDefaultSources(t *testing.T) {
	if os.Getenv("LITE_WSL_LIVE_MIRRORS") != "1" {
		t.Skip("set LITE_WSL_LIVE_MIRRORS=1 for read-only network samples")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if os.Getenv("LITE_WSL_LIVE_DIRECT") == "1" {
		transport.Proxy = nil
	}
	d := New(&http.Client{Transport: transport})
	results := d.Probe(context.Background(), Defaults().Sources, func(result Result) {
		t.Logf("%s latency=%s throughput=%.2f MiB/s size=%d error=%s", result.Source.Name, result.Latency, result.BytesPerSecond/(1<<20), result.Size, result.Error)
	})
	if path := os.Getenv("LITE_WSL_MIRROR_REPORT"); path != "" {
		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(data, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if len(Rank(results)) == 0 {
		t.Fatal("no live source succeeded; see recorded network errors")
	}
}

// Opt-in end-to-end download: fetches the real rootfs, verifies its SHA-256 and
// stops before the caller's import step, so no WSL registration is touched.
func TestLiveDownloadAndVerify(t *testing.T) {
	if os.Getenv("LITE_WSL_LIVE_DOWNLOAD") != "1" {
		t.Skip("set LITE_WSL_LIVE_DOWNLOAD=1 to fetch and verify the real image")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if os.Getenv("LITE_WSL_LIVE_DIRECT") == "1" {
		transport.Proxy = nil
	}
	d := New(&http.Client{Transport: transport})
	config := Defaults()
	for i := range config.Sources {
		config.Sources[i].Enabled = config.Sources[i].ID == "ustc"
	}
	dir := os.Getenv("LITE_WSL_LIVE_DEST")
	if dir == "" {
		dir = t.TempDir()
	}
	var size int64
	var sum string
	var reported int64
	err := d.Install(context.Background(), config, dir, func(_ context.Context, path string) error {
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			return err
		}
		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			return err
		}
		size, sum = info.Size(), hex.EncodeToString(hash.Sum(nil))
		return nil
	}, func(Result) {}, func(p Progress) {
		if p.Total > 0 && p.Done%(64<<20) < (1<<20) {
			t.Logf("%s %.0f/%.0f MiB", p.Phase, float64(p.Done)/(1<<20), float64(p.Total)/(1<<20))
		}
		if p.Phase == "verified" {
			reported = p.Total
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum != config.SHA256 {
		t.Fatalf("sha256 %s does not match pinned %s", sum, config.SHA256)
	}
	if size != reported || size <= 0 {
		t.Fatalf("archive is %d bytes, progress reported %d", size, reported)
	}
	t.Logf("verified %d bytes, sha256 %s", size, sum)
}
