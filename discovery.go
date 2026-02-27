package main

import (
	"os"
	"path/filepath"
	"strings"
)

// DiscoverDirectories finds all directories under root containing reviewable files,
// skipping excluded directories. If extensions is nil, all files match.
func DiscoverDirectories(root string, extensions map[string]bool, excludeDirs []string) ([]string, error) {
	dirs := make(map[string]bool)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		if d.IsDir() {
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if isExcluded(rel, excludeDirs) {
				return filepath.SkipDir
			}
			return nil
		}
		if extensions == nil || extensions[filepath.Ext(path)] {
			dir := filepath.Dir(path)
			rel, _ := filepath.Rel(root, dir)
			dirs[filepath.ToSlash(rel)] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	result := make([]string, 0, len(dirs))
	for d := range dirs {
		result = append(result, d)
	}
	sortStrings(result)
	return result, nil
}

// ListFiles returns all reviewable file paths (relative to root) in a directory.
// If extensions is nil, all files match.
func ListFiles(root, dir string, extensions map[string]bool) []string {
	absDir := filepath.Join(root, filepath.FromSlash(dir))
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return nil
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if extensions != nil && !extensions[filepath.Ext(e.Name())] {
			continue
		}
		files = append(files, dir+"/"+e.Name())
	}
	return files
}

// isExcluded checks if a relative path matches or is under any excluded directory.
func isExcluded(rel string, excludeDirs []string) bool {
	for _, ex := range excludeDirs {
		if rel == ex || strings.HasPrefix(rel, ex+"/") {
			return true
		}
	}
	return false
}

// simple insertion sort — stdlib sort.Strings requires import
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
