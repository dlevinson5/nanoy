package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed base_config.json
var baseConfigJSON []byte

type TokenRole string

const (
	RoleBackground   TokenRole = "background"
	RoleNormal       TokenRole = "normal"
	RoleKeyword      TokenRole = "keyword"
	RoleType         TokenRole = "type"
	RoleString       TokenRole = "string"
	RoleComment      TokenRole = "comment"
	RoleNumber       TokenRole = "number"
	RoleOperator     TokenRole = "operator"
	RoleFunction     TokenRole = "function"
	RolePreprocessor TokenRole = "preprocessor"
)

var roleOrder = []TokenRole{
	RoleBackground,
	RoleNormal,
	RoleKeyword,
	RoleType,
	RoleString,
	RoleComment,
	RoleNumber,
	RoleOperator,
	RoleFunction,
	RolePreprocessor,
}

var roleLabels = map[TokenRole]string{
	RoleBackground:   "Background",
	RoleNormal:       "Normal Text",
	RoleKeyword:      "Keyword",
	RoleType:         "Type",
	RoleString:       "String",
	RoleComment:      "Comment",
	RoleNumber:       "Number",
	RoleOperator:     "Operator",
	RoleFunction:     "Function",
	RolePreprocessor: "Preprocessor",
}

type ColorScheme struct {
	Background   string `json:"background,omitempty"`
	Normal       string `json:"normal,omitempty"`
	Keyword      string `json:"keyword,omitempty"`
	Type         string `json:"type,omitempty"`
	String       string `json:"string,omitempty"`
	Comment      string `json:"comment,omitempty"`
	Number       string `json:"number,omitempty"`
	Operator     string `json:"operator,omitempty"`
	Function     string `json:"function,omitempty"`
	Preprocessor string `json:"preprocessor,omitempty"`
}

type ExtConfig struct {
	Language string      `json:"language"`
	Colors   ColorScheme `json:"colors,omitempty"`
}

const (
	darkDefaultBg         = "c235"
	classicDefaultBg      = "c17"
	darkDefaultComment    = "c246"
	classicDefaultComment = "c7"
)

type Config struct {
	DarkMode      bool                 `json:"dark_mode"`
	SyntaxEnabled bool                 `json:"syntax_enabled"`
	LineNumbers   bool                 `json:"line_numbers"`
	TabSize       int                  `json:"tab_size"`
	DefaultColors ColorScheme          `json:"default_colors"`
	Extensions    map[string]ExtConfig `json:"extensions"`
}

func setDarkMode(c *Config, on bool) {
	if c == nil {
		return
	}
	c.DarkMode = on
	if on {
		if c.DefaultColors.Background == "" || c.DefaultColors.Background == classicDefaultBg {
			c.DefaultColors.Background = darkDefaultBg
		}
		if c.DefaultColors.Comment == "" || c.DefaultColors.Comment == classicDefaultComment {
			c.DefaultColors.Comment = darkDefaultComment
		}
	} else {
		if c.DefaultColors.Background == "" || c.DefaultColors.Background == darkDefaultBg {
			c.DefaultColors.Background = classicDefaultBg
		}
		if c.DefaultColors.Comment == "" || c.DefaultColors.Comment == darkDefaultComment {
			c.DefaultColors.Comment = classicDefaultComment
		}
	}
}

var cfg *Config

var fgPalette = []string{
	"bold white", "white", "c7", "gray",
	"bold yellow", "yellow", "c229", "c214", "c208",
	"bold green", "green", "c156",
	"bold cyan", "cyan", "c117",
	"bold magenta", "magenta", "c213",
	"bold red", "red",
	"bold blue", "blue",
	"c246", "black",
}

var bgPalette = []string{
	"blue", "c17", "c18", "black", "c233", "c235", "c236",
	"cyan", "green", "red", "magenta", "c7",
}

func (cs ColorScheme) get(r TokenRole) string {
	switch r {
	case RoleBackground:
		return cs.Background
	case RoleNormal:
		return cs.Normal
	case RoleKeyword:
		return cs.Keyword
	case RoleType:
		return cs.Type
	case RoleString:
		return cs.String
	case RoleComment:
		return cs.Comment
	case RoleNumber:
		return cs.Number
	case RoleOperator:
		return cs.Operator
	case RoleFunction:
		return cs.Function
	case RolePreprocessor:
		return cs.Preprocessor
	}
	return ""
}

func (cs ColorScheme) with(r TokenRole, v string) ColorScheme {
	switch r {
	case RoleBackground:
		cs.Background = v
	case RoleNormal:
		cs.Normal = v
	case RoleKeyword:
		cs.Keyword = v
	case RoleType:
		cs.Type = v
	case RoleString:
		cs.String = v
	case RoleComment:
		cs.Comment = v
	case RoleNumber:
		cs.Number = v
	case RoleOperator:
		cs.Operator = v
	case RoleFunction:
		cs.Function = v
	case RolePreprocessor:
		cs.Preprocessor = v
	}
	return cs
}

func (cs ColorScheme) merge(over ColorScheme) ColorScheme {
	out := cs
	for _, r := range roleOrder {
		if v := strings.TrimSpace(over.get(r)); v != "" {
			out = out.with(r, v)
		}
	}
	return out
}

func cloneConfig(src *Config) *Config {
	if src == nil {
		return nil
	}
	cp := *src
	cp.Extensions = make(map[string]ExtConfig, len(src.Extensions))
	for k, v := range src.Extensions {
		cp.Extensions[k] = v
	}
	return &cp
}

func configPath() string {
	if p := os.Getenv("NANOY_CONFIG"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ".nanoy"
	}
	return filepath.Join(home, ".nanoy")
}

func loadBaseConfig() *Config {
	var c Config
	if err := json.Unmarshal(baseConfigJSON, &c); err != nil {
		panic(err)
	}
	if c.TabSize <= 0 {
		c.TabSize = 4
	}
	if c.Extensions == nil {
		c.Extensions = map[string]ExtConfig{}
	}
	return &c
}

func normalizeExt(ext string) string {
	ext = strings.TrimSpace(strings.ToLower(ext))
	if ext == "" {
		return ""
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return ext
}

func loadConfig() (*Config, error) {
	base := loadBaseConfig()
	p := configPath()
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return base, nil
		}
		return base, err
	}
	var user struct {
		DarkMode      *bool                `json:"dark_mode"`
		SyntaxEnabled *bool                `json:"syntax_enabled"`
		LineNumbers   *bool                `json:"line_numbers"`
		TabSize       int                  `json:"tab_size"`
		DefaultColors ColorScheme          `json:"default_colors"`
		Extensions    map[string]ExtConfig `json:"extensions"`
	}
	if err := json.Unmarshal(data, &user); err != nil {
		return base, err
	}
	if user.DarkMode != nil {
		setDarkMode(base, *user.DarkMode)
	}
	if user.SyntaxEnabled != nil {
		base.SyntaxEnabled = *user.SyntaxEnabled
	}
	if user.LineNumbers != nil {
		base.LineNumbers = *user.LineNumbers
	}
	if user.TabSize > 0 {
		base.TabSize = user.TabSize
	}
	base.DefaultColors = base.DefaultColors.merge(user.DefaultColors)
	for k, v := range user.Extensions {
		nk := normalizeExt(k)
		if nk == "" {
			continue
		}
		cur := base.Extensions[nk]
		if v.Language != "" {
			cur.Language = strings.ToLower(strings.TrimSpace(v.Language))
		}
		cur.Colors = cur.Colors.merge(v.Colors)
		base.Extensions[nk] = cur
	}
	return base, nil
}

func saveConfig(c *Config) error {
	p := configPath()
	dir := filepath.Dir(p)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(p, data, 0o644)
}

func matchExtension(filename string, c *Config) string {
	if c == nil || filename == "" {
		return ""
	}
	base := strings.ToLower(filepath.Base(filename))
	if strings.HasPrefix(base, ".") && !strings.Contains(base[1:], ".") {
		if _, ok := c.Extensions[base]; ok {
			return base
		}
	}
	ext := normalizeExt(filepath.Ext(base))
	if ext != "" {
		if _, ok := c.Extensions[ext]; ok {
			return ext
		}
	}
	return ""
}

func detectLanguage(filename, firstLine string, c *Config) string {
	if ext := matchExtension(filename, c); ext != "" {
		if lang := c.Extensions[ext].Language; lang != "" {
			return lang
		}
	}
	fl := strings.TrimSpace(firstLine)
	if strings.HasPrefix(fl, "#!") {
		low := strings.ToLower(fl)
		switch {
		case strings.Contains(low, "python"):
			return "python"
		case strings.Contains(low, "bash"), strings.Contains(low, "zsh"), strings.HasSuffix(low, "/sh"), strings.Contains(low, " sh "):
			return "bash"
		case strings.Contains(low, "node"), strings.Contains(low, "deno"), strings.Contains(low, "bun"):
			return "javascript"
		}
	}
	return "text"
}

func resolveColors(filename, firstLine string, c *Config) (ColorScheme, string) {
	if c == nil {
		c = loadBaseConfig()
	}
	lang := detectLanguage(filename, firstLine, c)
	cs := c.DefaultColors
	if ext := matchExtension(filename, c); ext != "" {
		cs = cs.merge(c.Extensions[ext].Colors)
	}
	if cs.Background == "" {
		if c.DarkMode {
			cs.Background = darkDefaultBg
		} else {
			cs.Background = classicDefaultBg
		}
	}
	if cs.Normal == "" {
		cs.Normal = "bold white"
	}
	return cs, lang
}

func bgSpec(bg string) string {
	bg = strings.TrimSpace(bg)
	if bg == "" {
		return "on_" + classicDefaultBg
	}
	if strings.HasPrefix(bg, "on_") {
		return bg
	}
	return "on_" + bg
}

func composeStyle(fg, bg string) uint32 {
	var parts []string
	for _, w := range strings.Fields(fg) {
		if !strings.HasPrefix(w, "on_") {
			parts = append(parts, w)
		}
	}
	parts = append(parts, bgSpec(bg))
	spec := strings.Join(parts, " ")
	return safeStyle(spec, "bold white on_"+classicDefaultBg)
}

func sortedExtensions(c *Config) []string {
	if c == nil {
		return nil
	}
	out := make([]string, 0, len(c.Extensions))
	for k := range c.Extensions {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func cycleColor(cur string, palette []string, dir int) string {
	cur = strings.TrimSpace(cur)
	for i, p := range palette {
		if p == cur {
			return palette[(i+dir+len(palette))%len(palette)]
		}
	}
	if dir < 0 {
		return palette[len(palette)-1]
	}
	return palette[0]
}

func toggleBold(cur string) string {
	fs := strings.Fields(cur)
	has := false
	out := make([]string, 0, len(fs)+1)
	for _, f := range fs {
		if f == "bold" {
			has = true
			continue
		}
		out = append(out, f)
	}
	if !has {
		out = append([]string{"bold"}, out...)
	}
	if len(out) == 0 {
		return "white"
	}
	return strings.Join(out, " ")
}

func sampleSnippet(lang string) []string {
	switch lang {
	case "python":
		return []string{
			"# Python sample",
			"@dataclass",
			"def greet(name: str, count: int = 3) -> None:",
			"    msg = f\"Hello {name}\"",
			"    for i in range(count):",
			"        print(msg, i + 1)",
		}
	case "bash":
		return []string{
			"#!/usr/bin/env bash",
			"# Bash sample",
			"NAME=\"nanoy\"",
			"if [ -n \"$NAME\" ]; then",
			"  echo \"Hello $NAME\" # greeting",
			"fi",
		}
	case "c":
		return []string{
			"#include <stdio.h>",
			"/* C sample */",
			"int main(int argc, char **argv) {",
			"    const int n = 42;",
			"    printf(\"val=%d\\n\", n);",
			"    return 0;",
			"}",
		}
	case "cpp":
		return []string{
			"#include <iostream>",
			"// C++ sample",
			"int main() {",
			"    std::string s = \"nanoy\";",
			"    for (int i = 0; i < 3; ++i) std::cout << s;",
			"    return 0;",
			"}",
		}
	case "go":
		return []string{
			"package main",
			"// Go sample",
			"func add(a, b int) int {",
			"    msg := \"sum\"",
			"    println(msg, a+b)",
			"    return a + b",
			"}",
		}
	case "rust":
		return []string{
			"#[derive(Debug)]",
			"// Rust sample",
			"fn main() {",
			"    let count: usize = 42;",
			"    println!(\"nanoy {}\", count);",
			"}",
		}
	case "typescript":
		return []string{
			"// TypeScript sample",
			"@sealed",
			"interface User { name: string; id: number; }",
			"export function greet(u: User): string {",
			"    return `Hi ${u.name} #${u.id}`;",
			"}",
		}
	case "javascript":
		return []string{
			"// JavaScript sample",
			"const items = [1, 2, 3];",
			"function total(arr) {",
			"    console.log(\"items:\", arr.length);",
			"    return arr.reduce((a, b) => a + b, 0);",
			"}",
		}
	default:
		return []string{
			"// Plain text / default preview",
			"func example(count int) string {",
			"    const msg = \"hello nanoy\";",
			"    return msg; // 123",
			"}",
		}
	}
}
