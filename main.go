package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const version = "0.1.0"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s %v\n", colorRed("error:"), err)
		os.Exit(1)
	}
}

func run() error {
	// parse flags
	var (
		flagRoot       string
		flagAgent      string
		flagHelp       bool
		flagListAgents bool
		flagDryRun     bool
		flagReset      bool
		flagInit       bool
		remaining      []string
	)

	args := os.Args[1:]

	// detect init subcommand
	if len(args) > 0 && args[0] == "init" {
		flagInit = true
		args = args[1:]
	}

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--root":
			if i+1 < len(args) {
				flagRoot = args[i+1]
				i++
			}
		case "--agent":
			if i+1 < len(args) {
				flagAgent = args[i+1]
				i++
			}
		case "--help", "-h":
			flagHelp = true
		case "--list-agents":
			flagListAgents = true
		case "--dry-run":
			flagDryRun = true
		case "--no-color":
			colorDisabled = true
		case "--reset":
			flagReset = true
		default:
			remaining = append(remaining, args[i])
		}
	}

	if flagHelp {
		printUsage()
		return nil
	}

	if flagInit {
		root, err := resolveRoot(flagRoot)
		if err != nil {
			return err
		}
		return doInit(root)
	}

	root, err := resolveRoot(flagRoot)
	if err != nil {
		return err
	}

	if flagListAgents {
		return doListAgents(root)
	}

	PreventSleep()
	defer AllowSleep()

	// select agent
	agentName := flagAgent
	if agentName == "" {
		agentName, err = selectAgent(root)
		if err != nil {
			return err
		}
	}

	// load agent config and prompt template
	cfg, promptTemplate, err := LoadAgent(root, agentName)
	if err != nil {
		return err
	}

	// handle --reset
	if flagReset {
		return doReset(root, cfg)
	}

	// check that claude CLI is available
	if _, err := exec.LookPath("claude"); err != nil {
		return fmt.Errorf("claude CLI not found in PATH; install it from https://docs.anthropic.com/en/docs/claude-code")
	}

	// load history
	history := NewHistory()
	histPath := filepath.Join(root, cfg.HistoryFile)
	if err := os.MkdirAll(filepath.Dir(histPath), 0755); err != nil {
		return fmt.Errorf("creating history dir: %w", err)
	}
	if err := history.Load(histPath); err != nil {
		return fmt.Errorf("loading history: %w", err)
	}

	// ensure findings dir exists
	findDir := filepath.Join(root, cfg.FindingsDir)
	if err := os.MkdirAll(findDir, 0755); err != nil {
		return fmt.Errorf("creating findings dir: %w", err)
	}

	// build directory list
	var directories []string
	if len(remaining) > 0 {
		directories = remaining
	} else {
		directories, err = DiscoverDirectories(root, cfg.Extensions, cfg.ExcludeDirs)
		if err != nil {
			return fmt.Errorf("discovering directories: %w", err)
		}
	}

	now := time.Now().Unix()

	// filter to directories that need review
	var queue []string
	for _, dir := range directories {
		absDir := filepath.Join(root, filepath.FromSlash(dir))
		info, statErr := os.Stat(absDir)
		if statErr != nil || !info.IsDir() {
			continue
		}
		if history.NeedsReview(root, dir, now, cfg.Cooldown, cfg.Extensions) {
			queue = append(queue, dir)
		}
	}

	if flagDryRun {
		return doDryRun(cfg, queue, root)
	}

	if len(queue) == 0 {
		fmt.Println("All directories are up to date.")
		fmt.Println("Use --reset to clear history and start fresh.")
		return nil
	}

	fmt.Println(colorBold("=== Codebase Dispatcher ==="))
	fmt.Printf("Agent: %s [%s / %s]\n", colorCyan(cfg.Name), cfg.Model, cfg.Effort)
	fmt.Printf("Reviewing: %d directories\n\n", len(queue))

	reviewed := 0
	skipped := 0

	for i, dir := range queue {
		files := ListFiles(root, dir, cfg.Extensions)
		if len(files) == 0 {
			continue
		}

		findFile := filepath.Join(findDir, findingsFilename(dir))

		fmt.Printf("%s Reviewing %s (%d files)...\n",
			colorCyan(fmt.Sprintf("[%d/%d]", i+1, len(queue))), dir, len(files))

		// read previous findings
		var previousFindings string
		data, readErr := os.ReadFile(findFile)
		if readErr == nil && len(data) > 0 {
			previousFindings = string(data)
		}

		prompt := BuildPrompt(promptTemplate, dir, files, previousFindings)
		result, err := invokeAgent(root, prompt, cfg)
		if err != nil {
			fmt.Printf("  %s review of %s failed: %v, skipping\n", colorYellow("Warning:"), dir, err)
			skipped++
			continue
		}

		// treat empty results as incomplete
		trimmed := strings.TrimSpace(result)
		if len(trimmed) == 0 {
			fmt.Printf("  %s review of %s returned empty, skipping\n", colorYellow("Warning:"), dir)
			skipped++
			continue
		}

		// write findings
		timestamp := time.Now().Format("2006-01-02 15:04")
		entry := fmt.Sprintf("\n## Review (%s)\n\n%s\n", timestamp, result)
		f, err := os.OpenFile(findFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("writing findings for %s: %w", dir, err)
		}
		f.WriteString(entry)
		f.Close()

		history.Update(dir, now)
		if err := history.Save(histPath); err != nil {
			return fmt.Errorf("saving history: %w", err)
		}

		reviewed++
		fmt.Printf("  Done. Findings: %s\n", findFile)
	}

	fmt.Println()
	fmt.Println(colorGreen("=== Review complete ==="))
	fmt.Printf("Reviewed: %d | Skipped: %d\n", reviewed, skipped)
	fmt.Printf("Findings in: %s/\n", cfg.FindingsDir)
	return nil
}

// resolveRoot determines the codebase root directory.
func resolveRoot(flag string) (string, error) {
	root := flag

	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("getting working directory: %w", err)
		}

		fmt.Printf("Codebase root path [%s]: ", cwd)
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" {
			root = cwd
		} else {
			root = line
		}
	}

	// expand ~
	if strings.HasPrefix(root, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expanding home directory: %w", err)
		}
		root = filepath.Join(home, root[1:])
	}

	// resolve to absolute
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolving path: %w", err)
	}
	root = abs

	// validate
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("path does not exist or is not a directory: %s", root)
	}

	return root, nil
}

// doInit creates .dispatcher/agents/ and copies bundled agents into it.
func doInit(root string) error {
	agentsTarget := filepath.Join(root, ".dispatcher", agentsDirName)
	if err := os.MkdirAll(agentsTarget, 0755); err != nil {
		return fmt.Errorf("creating agents directory: %w", err)
	}

	// find bundled agents alongside the executable
	var bundledDir string
	if exePath, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exePath), agentsDirName)
		if info, statErr := os.Stat(candidate); statErr == nil && info.IsDir() {
			bundledDir = candidate
		}
	}

	copied := 0
	if bundledDir != "" {
		entries, err := os.ReadDir(bundledDir)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
					continue
				}
				src := filepath.Join(bundledDir, e.Name())
				dst := filepath.Join(agentsTarget, e.Name())

				// don't overwrite existing project-local agents
				if _, err := os.Stat(dst); err == nil {
					fmt.Printf("  skipped %s (already exists)\n", e.Name())
					continue
				}

				data, err := os.ReadFile(src)
				if err != nil {
					fmt.Printf("  %s could not read %s: %v\n", colorYellow("warning:"), e.Name(), err)
					continue
				}
				if err := os.WriteFile(dst, data, 0644); err != nil {
					fmt.Printf("  %s could not write %s: %v\n", colorYellow("warning:"), e.Name(), err)
					continue
				}
				fmt.Printf("  copied %s\n", e.Name())
				copied++
			}
		}
	}

	if copied == 0 && bundledDir == "" {
		fmt.Println("No bundled agents found alongside executable.")
		fmt.Printf("Place .md agent files in: %s\n", agentsTarget)
	} else if copied > 0 {
		fmt.Printf("\nCopied %d agent(s) into .dispatcher/agents/.\n", copied)
	} else {
		fmt.Println("\nAll agents already exist in .dispatcher/agents/.")
	}

	fmt.Println("\nCustomize them for your project.")
	fmt.Println("Consider adding to .gitignore:")
	fmt.Println("  .dispatcher/history/")
	fmt.Println("  .dispatcher/findings/")
	return nil
}

// doListAgents prints all available agents with their metadata.
func doListAgents(root string) error {
	agents, err := ListAgents(root)
	if err != nil {
		return err
	}

	fmt.Println(colorBold("Available agents:"))
	for _, name := range agents {
		cfg, _, err := LoadAgent(root, name)
		if err != nil {
			fmt.Printf("  %s (error loading)\n", name)
			continue
		}
		extStr := "all files"
		if cfg.Extensions != nil {
			exts := make([]string, 0, len(cfg.Extensions))
			for e := range cfg.Extensions {
				exts = append(exts, e)
			}
			extStr = strings.Join(exts, ", ")
		}
		fmt.Printf("  %s  model=%s  effort=%s  extensions=%s\n",
			colorCyan(name), cfg.Model, cfg.Effort, extStr)
	}
	return nil
}

// doDryRun prints the review queue without invoking agents.
func doDryRun(cfg AgentConfig, queue []string, root string) error {
	fmt.Println(colorBold("=== Dry Run ==="))
	fmt.Printf("Agent: %s [%s / %s]\n\n", colorCyan(cfg.Name), cfg.Model, cfg.Effort)

	if len(queue) == 0 {
		fmt.Println("No directories need review.")
		return nil
	}

	totalFiles := 0
	for _, dir := range queue {
		files := ListFiles(root, dir, cfg.Extensions)
		totalFiles += len(files)
		fmt.Printf("  %s (%d files)\n", dir, len(files))
	}

	fmt.Printf("\nTotal: %d directories, %d files\n", len(queue), totalFiles)
	return nil
}

func doReset(root string, cfg AgentConfig) error {
	histPath := filepath.Join(root, cfg.HistoryFile)
	findDir := filepath.Join(root, cfg.FindingsDir)
	os.Remove(histPath)
	os.RemoveAll(findDir)
	fmt.Printf("Review history and findings cleared for agent: %s\n", cfg.Name)
	return nil
}

// findingsFilename converts a directory path to a flat filename: systems/ai → systems--ai.md
func findingsFilename(dir string) string {
	return strings.ReplaceAll(dir, "/", "--") + ".md"
}

func printUsage() {
	w := os.Stdout
	fmt.Fprintln(w, colorBold("codebase-dispatcher")+" v"+version)
	fmt.Fprintln(w, "Dispatch AI agents to review your codebase directory-by-directory.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, colorBold("Usage:"))
	fmt.Fprintln(w, "  codebase-dispatcher [flags] [directories...]")
	fmt.Fprintln(w, "  codebase-dispatcher init [--root <path>]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, colorBold("Flags:"))
	printFlag(w, "--root <path>", "Set codebase root (default: prompt interactively)")
	printFlag(w, "--agent <name>", "Select agent by name (default: prompt interactively)")
	printFlag(w, "--list-agents", "List available agents and exit")
	printFlag(w, "--dry-run", "Show review queue without invoking agents")
	printFlag(w, "--reset", "Clear history and findings for the selected agent")
	printFlag(w, "--no-color", "Disable colored output")
	printFlag(w, "--help, -h", "Show this help")
	fmt.Fprintln(w)
	fmt.Fprintln(w, colorBold("Subcommands:"))
	printFlag(w, "init", "Create .dispatcher/agents/ and copy bundled agents")
	fmt.Fprintln(w)
	fmt.Fprintln(w, colorBold("Agent files:"))
	fmt.Fprintln(w, "  Agents are .md files with YAML frontmatter. Searched in:")
	fmt.Fprintln(w, "    1. <root>/.dispatcher/agents/  (project-local, takes priority)")
	fmt.Fprintln(w, "    2. <exe-dir>/agents/           (bundled with binary)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, colorBold("Frontmatter fields:"))
	fmt.Fprintln(w, "  model:        Claude model (default: sonnet)")
	fmt.Fprintln(w, "  effort:       Effort level (default: medium)")
	fmt.Fprintln(w, "  allowedTools: Comma-separated tools (default: Read,Grep)")
	fmt.Fprintln(w, "  extensions:   File extensions to review, e.g. .go,.js (default: all)")
	fmt.Fprintln(w, "  exclude:      Extra dirs to skip, e.g. .godot,.mono")
	fmt.Fprintln(w, "  cooldown:     Seconds before re-reviewing (default: 36000)")
}

func printFlag(w io.Writer, flag, desc string) {
	fmt.Fprintf(w, "  %-20s %s\n", flag, desc)
}
