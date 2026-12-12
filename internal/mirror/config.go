// Package mirror probes and downloads identical rootfs images from independent sources.
package mirror

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Source struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
}

type Config struct {
	Image       string   `json:"image"`
	SHA256      string   `json:"sha256"`
	InstallRoot string   `json:"installRoot"`
	Sources     []Source `json:"sources"`
}

// The pinned digest was checked against Canonical's HTTPS SHA256SUMS and USTC/SJTUG.
// All candidates must provide these same bytes; source selection cannot change the OS.
func Defaults() Config {
	const file = "wsl/releases/24.04/current/ubuntu-noble-wsl-amd64-wsl.rootfs.tar.gz"
	return Config{
		Image:  "Ubuntu 24.04 LTS (amd64)",
		SHA256: "8251e27ffff381a4af5f41dcb94d867de3e0d9774a9241908ab34555d99315ea",
		Sources: []Source{
			{"official", "Ubuntu official", "https://cloud-images.ubuntu.com/" + file, true},
			{"ustc", "USTC", "https://mirrors.ustc.edu.cn/ubuntu-cloud-images/" + file, true},
			{"sjtu", "SJTUG", "https://mirror.sjtu.edu.cn/ubuntu-cloud-images/" + file, true},
			{"tuna", "TUNA", "https://mirrors.tuna.tsinghua.edu.cn/ubuntu-cloud-images/" + file, true},
		},
	}
}

func (c Config) Clone() Config {
	c.Sources = append([]Source(nil), c.Sources...)
	return c
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Image) == "" {
		return errors.New("image name is required")
	}
	if len(c.SHA256) != 64 {
		return errors.New("sha256 must contain 64 hexadecimal characters")
	}
	if _, err := hex.DecodeString(c.SHA256); err != nil {
		return errors.New("sha256 must contain 64 hexadecimal characters")
	}
	if len(c.Sources) == 0 || len(c.Sources) > 12 {
		return errors.New("configure between 1 and 12 sources")
	}
	ids := map[string]bool{}
	for _, s := range c.Sources {
		if strings.TrimSpace(s.ID) == "" || ids[s.ID] || strings.TrimSpace(s.Name) == "" {
			return errors.New("each source needs a unique id and a name")
		}
		ids[s.ID] = true
		u, err := url.Parse(s.URL)
		if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
			return fmt.Errorf("source %s needs an HTTP(S) URL without credentials or fragments", s.Name)
		}
	}
	return nil
}

func Parse(text string) (Config, error) {
	var c Config
	if err := json.Unmarshal([]byte(text), &c); err != nil {
		return c, err
	}
	return c, c.Validate()
}

func (c Config) JSON() string {
	b, _ := json.MarshalIndent(c, "", "  ")
	return string(b)
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Defaults(), err
	}
	c, err := Parse(string(b))
	if err != nil {
		return Defaults(), err
	}
	return c, nil
}

// Save keeps a backup and atomically replaces only the mirror configuration file.
func Save(path string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil {
		if err := os.WriteFile(path+".bak", old, 0600); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".mirrors-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.WriteString(c.JSON() + "\n"); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
