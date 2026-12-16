package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Prompt 一条提示词
type Prompt struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Icon    string `json:"icon"`
	Content string `json:"content"`
}

// Settings 应用设置
const defaultEnterDelayMs = 650
const maxEnterDelayMs = 5000

type Settings struct {
	EnterDelayMs int    `json:"enterDelayMs"`
	Paste        string `json:"paste,omitempty"`
	Mode         string `json:"mode"` // fill = 仅填入 | send = 直接发送
}

// Store 负责配置的持久化（JSON 文件，自动保存）
type Store struct {
	file string
}

func userConfigFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "prompt-floating", "config.json")
}

func newStore() *Store {
	s := &Store{file: userConfigFile()}
	_ = os.MkdirAll(filepath.Dir(s.file), 0o755)
	return s
}

// LoadSettings 读取设置；文件不存在时返回默认值
func (s *Store) LoadSettings() Settings {
	def := Settings{Mode: "fill", EnterDelayMs: defaultEnterDelayMs}
	data, err := os.ReadFile(s.file)
	if err != nil {
		return def
	}
	var all struct {
		Settings Settings `json:"settings"`
	}
	all.Settings = def
	if err := json.Unmarshal(data, &all); err != nil || all.Settings.Mode == "" {
		return def
	}
	if all.Settings.EnterDelayMs < 0 || all.Settings.EnterDelayMs > maxEnterDelayMs {
		all.Settings.EnterDelayMs = defaultEnterDelayMs
	}
	return all.Settings
}

// SaveSettings 写入设置（与提示词一起整体保存）
func (s *Store) SaveSettings(st Settings) error {
	return s.saveAll(st, nil)
}

// LoadPrompts 读取提示词列表：配置文件不存在时给默认值，
// 存在但列表为空时就是空（用户把条目全删了）。
func (s *Store) LoadPrompts() []Prompt {
	data, err := os.ReadFile(s.file)
	if err != nil {
		return DefaultPrompts
	}
	var all struct {
		Prompts []Prompt `json:"prompts"`
	}
	if err := json.Unmarshal(data, &all); err != nil {
		return DefaultPrompts
	}
	if all.Prompts == nil {
		return DefaultPrompts
	}
	return all.Prompts
}

// SavePrompts 保存提示词列表
func (s *Store) SavePrompts(ps []Prompt) error {
	st := s.LoadSettings()
	return s.saveAll(st, ps)
}

func (s *Store) saveAll(st Settings, ps []Prompt) error {
	if ps == nil {
		ps = s.LoadPrompts()
	}
	if ps == nil {
		ps = []Prompt{}
	}
	// 先写临时文件再改名，避免写坏配置
	full := struct {
		Settings Settings `json:"settings"`
		Prompts  []Prompt `json:"prompts"`
	}{st, ps}
	data, _ := json.MarshalIndent(full, "", "  ")
	tmp := s.file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("写入配置失败: %w", err)
	}
	return os.Rename(tmp, s.file)
}

// DefaultPrompts 内置的两条提示词
var DefaultPrompts = []Prompt{
	{ID: "p1", Name: "那你做啊", Icon: "💢", Content: "那你做啊"},
	{ID: "p2", Name: "提交所需代码 push", Icon: "🚀", Content: "提交所需代码 push"},
}
