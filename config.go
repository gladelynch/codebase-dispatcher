package main

// defaultExcludeDirs are directories skipped by default for all agents.
// Agents can add to this list via the "exclude:" frontmatter field.
var defaultExcludeDirs = []string{
	".git",
	".hg",
	".svn",
	".claude",
	".dispatcher",
	"node_modules",
	"vendor",
	"__pycache__",
	".venv",
	"venv",
	"build",
	"dist",
	"target",
	"bin",
	"obj",
	".idea",
	".vscode",
}
