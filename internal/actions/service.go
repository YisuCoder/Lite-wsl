package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"lite-wsl/internal/wsl"
)

type Action struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Command         string   `json:"command"`
	Scope           string   `json:"scope"` // 范围：all / specific / pattern
	Distros         []string `json:"distros,omitempty"`
	Pattern         string   `json:"pattern,omitempty"`
	RunInTerminal   bool     `json:"runInTerminal"`
	Confirm         bool     `json:"confirm"`
	RequiresStopped bool     `json:"requiresStopped"`
	RequiresSudo    bool     `json:"requiresSudo"`
}

type Runner interface {
	Launch(ctx context.Context, kind string, d wsl.Distro, command string) error
	Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error)
}

type Service struct {
	mu      sync.Mutex
	Path    string
	Actions []Action
}

func NewService(path string) *Service { return &Service{Path: path} }

func (a Action) Validate() error {
	if strings.TrimSpace(a.ID) == "" || strings.TrimSpace(a.Name) == "" {
		return errors.New("动作 id 与名称不能为空")
	}
	if strings.TrimSpace(a.Command) == "" {
		return errors.New("命令不能为空")
	}
	switch a.Scope {
	case "all", "specific", "pattern":
	default:
		return errors.New("scope 只能是 all、specific 或 pattern")
	}
	if a.Scope == "pattern" {
		if _, e := regexp.Compile(a.Pattern); e != nil {
			return fmt.Errorf("正则无效: %w", e)
		}
	}
	if a.Scope == "specific" && len(a.Distros) == 0 {
		return errors.New("specific 范围需至少一个发行版")
	}
	return nil
}

func ValidateAll(list []Action) error {
	ids := map[string]bool{}
	for _, a := range list {
		if e := a.Validate(); e != nil {
			return fmt.Errorf("%s: %w", a.Name, e)
		}
		if ids[a.ID] {
			return fmt.Errorf("重复的动作 id: %s", a.ID)
		}
		ids[a.ID] = true
	}
	return nil
}

func (s *Service) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, e := os.ReadFile(s.Path)
	if errors.Is(e, os.ErrNotExist) {
		s.Actions = nil
		return nil
	}
	if e != nil {
		return e
	}
	var list []Action
	if e := json.Unmarshal(b, &list); e != nil {
		return fmt.Errorf("动作配置损坏: %w", e)
	}
	if e := ValidateAll(list); e != nil {
		return e
	}
	s.Actions = list
	return nil
}

func (s *Service) Save(list []Action) error {
	if e := ValidateAll(list); e != nil {
		return e
	}
	b, e := json.MarshalIndent(list, "", "  ")
	if e != nil {
		return e
	}
	if e := os.MkdirAll(filepath.Dir(s.Path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(s.Path), ".actions-*.tmp")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.Write(append(b, '\n')); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if e = os.Rename(tmp, s.Path); e != nil {
		return e
	}
	s.mu.Lock()
	s.Actions = list
	s.mu.Unlock()
	return nil
}

func (s *Service) List() []Action {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Action(nil), s.Actions...)
}

func (s *Service) Export(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("导出路径必须是绝对路径")
	}
	return s.Save(s.List()) // 由调用方先改 Path 不适用，见 ExportTo
}
func (s *Service) ExportTo(path string) error {
	list := s.List()
	if e := ValidateAll(list); e != nil {
		return e
	}
	b, e := json.MarshalIndent(list, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(path, b, 0600)
}
func (s *Service) Import(path string) error {
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	var list []Action
	if e := json.Unmarshal(b, &list); e != nil {
		return fmt.Errorf("动作文件解析失败: %w", e)
	}
	if e := ValidateAll(list); e != nil {
		return e
	}
	return s.Save(list)
}

var token = regexp.MustCompile(`\$\{?DISTRO_(NAME|ID)\}?`)

func shellQuote(v string) string { return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'" }

// Expand 仅生成独立参数形式的显示预览；执行路径使用环境变量，不使用文本替换。
func Expand(command string, d wsl.Distro) string {
	return token.ReplaceAllStringFunc(command, func(m string) string {
		if strings.Contains(m, "NAME") {
			return shellQuote(d.Name)
		}
		return shellQuote(d.ID)
	})
}

func Match(a Action, d wsl.Distro) bool {
	switch a.Scope {
	case "all":
		return true
	case "specific":
		for _, n := range a.Distros {
			if n == d.Name {
				return true
			}
		}
		return false
	case "pattern":
		re, e := regexp.Compile(a.Pattern)
		return e == nil && re.MatchString(d.Name)
	}
	return false
}

// Run 不保存口令、不把口令拼进参数；sudo 交互一律在终端完成。
func Run(ctx context.Context, r Runner, a Action, d wsl.Distro) (string, error) {
	if e := a.Validate(); e != nil {
		return "", e
	}
	if !Match(a, d) {
		return "", errors.New("该发行版不在动作范围内")
	}
	if a.RequiresStopped && d.State != wsl.Stopped {
		return "", errors.New("该动作要求发行版已停止")
	}
	// 变量通过环境参数传入，避免把发行版名拼入用户命令的引号上下文。
	cmd := "env " + shellQuote("DISTRO_NAME="+d.Name) + " " + shellQuote("DISTRO_ID="+d.ID) + " sh -lc " + shellQuote(a.Command)
	if a.RequiresSudo {
		if !a.RunInTerminal {
			return "", errors.New("需要 sudo 的动作必须勾选“在终端运行”，密码只在终端交互")
		}
		cmd = "sudo -- " + cmd
	}
	if a.RunInTerminal {
		return "", r.Launch(ctx, "terminal", d, cmd)
	}
	out, e := r.Exec(ctx, d, false, nil, "env", "DISTRO_NAME="+d.Name, "DISTRO_ID="+d.ID, "sh", "-lc", a.Command)
	return out, e
}
