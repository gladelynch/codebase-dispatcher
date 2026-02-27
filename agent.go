package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	agentsDirName   = "agents"
	historyFileBase = ".dispatcher/history/.history-%s.json"
	findingsDirBase = ".dispatcher/findings/%s"
)

type AgentConfig struct {
	Name         string
	Model        string
	Effort       string
	AllowedTools string
	Extensions   map[string]bool
	ExcludeDirs  []string
	Cooldown     int64
	HistoryFile  string
	FindingsDir  string
}

// agentSearchPaths returns the directories to search for agents, in priority order.
// Project-local agents take precedence over bundled agents.
func agentSearchPaths(root string) []string {
	paths := []string{
		filepath.Join(root, ".dispatcher", agentsDirName),
	}
	if exePath, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exePath), agentsDirName))
	}
	return paths
}

// LoadAgent reads <name>.md from the first matching agent directory, parses frontmatter, returns config and prompt body.
func LoadAgent(root, name string) (AgentConfig, string, error) {
	for _, dir := range agentSearchPaths(root) {
		path := filepath.Join(dir, name+".md")
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		meta, body := parseAgentFile(string(data))
		cfg := buildAgentConfig(name, meta)
		return cfg, body, nil
	}
	return AgentConfig{}, "", fmt.Errorf("agent not found: %s", name)
}

// buildAgentConfig constructs an AgentConfig from parsed frontmatter metadata.
func buildAgentConfig(name string, meta map[string]string) AgentConfig {
	cfg := AgentConfig{
		Name:         name,
		Model:        metaOrDefault(meta, "model", "sonnet"),
		Effort:       metaOrDefault(meta, "effort", "medium"),
		AllowedTools: metaOrDefault(meta, "allowedTools", "Read,Grep"),
		HistoryFile:  fmt.Sprintf(historyFileBase, name),
		FindingsDir:  fmt.Sprintf(findingsDirBase, name),
		Cooldown:     36000, // default 10 hours
	}

	// parse extensions
	if ext, ok := meta["extensions"]; ok && ext != "" {
		cfg.Extensions = make(map[string]bool)
		for _, e := range strings.Split(ext, ",") {
			e = strings.TrimSpace(e)
			if e == "" {
				continue
			}
			if !strings.HasPrefix(e, ".") {
				e = "." + e
			}
			cfg.Extensions[e] = true
		}
	}

	// parse exclude dirs and merge with defaults
	cfg.ExcludeDirs = append(cfg.ExcludeDirs, defaultExcludeDirs...)
	if exc, ok := meta["exclude"]; ok && exc != "" {
		for _, d := range strings.Split(exc, ",") {
			d = strings.TrimSpace(d)
			if d != "" {
				cfg.ExcludeDirs = append(cfg.ExcludeDirs, d)
			}
		}
	}

	// parse cooldown
	if cd, ok := meta["cooldown"]; ok && cd != "" {
		if v, err := strconv.ParseInt(cd, 10, 64); err == nil && v > 0 {
			cfg.Cooldown = v
		}
	}

	return cfg
}

// ListAgents returns agent names (without .md extension) merged from all agent directories.
// Project-local agents override bundled agents with the same name.
func ListAgents(root string) ([]string, error) {
	seen := make(map[string]bool)
	var names []string

	for _, dir := range agentSearchPaths(root) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			name := strings.TrimSuffix(e.Name(), ".md")
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}

	if len(names) == 0 {
		return nil, fmt.Errorf("no agents found; run 'codebase-dispatcher init' to set up agents, or place .md files in .dispatcher/agents/")
	}

	return names, nil
}

// selectAgent shows an interactive menu or auto-selects if only one agent exists.
func selectAgent(root string) (string, error) {
	agents, err := ListAgents(root)
	if err != nil {
		return "", err
	}
	if len(agents) == 1 {
		fmt.Printf("Using agent: %s\n", agents[0])
		return agents[0], nil
	}

	// load metadata for display
	fmt.Println("Available agents:")
	for i, name := range agents {
		cfg, _, err := LoadAgent(root, name)
		if err != nil {
			fmt.Printf("  %d) %s (error loading)\n", i+1, name)
			continue
		}
		fmt.Printf("  %d) %s [%s / %s]\n", i+1, name, cfg.Model, cfg.Effort)
	}

	fmt.Print("\nSelect agent: ")
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)

	// try as number
	for i, name := range agents {
		if line == fmt.Sprintf("%d", i+1) || line == name {
			return name, nil
		}
	}
	return "", fmt.Errorf("invalid selection: %s", line)
}

// invokeAgent runs claude CLI with the given prompt and agent config.
func invokeAgent(root, prompt string, cfg AgentConfig) (string, error) {
	cmd := exec.Command("claude", "-p", prompt,
		"--model", cfg.Model,
		"--allowedTools", cfg.AllowedTools,
		"--effort", cfg.Effort,
		"--verbose",
	)
	cmd.Dir = root
	cmd.Stderr = os.Stderr

	var buf bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &buf)

	if err := cmd.Run(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// parseAgentFile splits frontmatter (between --- delimiters) from the body.
func parseAgentFile(content string) (map[string]string, string) {
	meta := make(map[string]string)

	if !strings.HasPrefix(content, "---\n") {
		return meta, content
	}

	rest := content[4:] // skip opening ---\n
	end := strings.Index(rest, "\n---\n")
	if end == -1 {
		return meta, content
	}

	frontmatter := rest[:end]
	body := rest[end+5:] // skip \n---\n

	for _, line := range strings.Split(frontmatter, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			meta[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}

	return meta, body
}

func metaOrDefault(m map[string]string, key, def string) string {
	if v, ok := m[key]; ok && v != "" {
		return v
	}
	return def
}
