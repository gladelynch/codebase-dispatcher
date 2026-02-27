package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type DirEntry struct {
	Dir        string `json:"dir"`
	ReviewedAt int64  `json:"reviewedAt"`
}

type History struct {
	entries map[string]*DirEntry
}

func NewHistory() *History {
	return &History{entries: make(map[string]*DirEntry)}
}

func (h *History) Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	var list []DirEntry
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	h.entries = make(map[string]*DirEntry, len(list))
	for i := range list {
		h.entries[list[i].Dir] = &list[i]
	}
	return nil
}

func (h *History) Save(path string) error {
	list := make([]DirEntry, 0, len(h.entries))
	for _, e := range h.entries {
		list = append(list, *e)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (h *History) GetReviewedAt(dir string) int64 {
	if e, ok := h.entries[dir]; ok {
		return e.ReviewedAt
	}
	return 0
}

func (h *History) Update(dir string, reviewedAt int64) {
	if e, ok := h.entries[dir]; ok {
		e.ReviewedAt = reviewedAt
		return
	}
	h.entries[dir] = &DirEntry{Dir: dir, ReviewedAt: reviewedAt}
}

// NeedsReview checks whether a directory should be reviewed based on file mtimes
// and cooldown. Returns true if the directory has never been reviewed, has files
// modified since last review, or the cooldown has elapsed.
func (h *History) NeedsReview(root, dir string, now, cooldown int64, extensions map[string]bool) bool {
	reviewedAt := h.GetReviewedAt(dir)

	// never reviewed
	if reviewedAt == 0 {
		return true
	}

	// too recent — skip
	if now-reviewedAt < cooldown {
		return false
	}

	// check if any file was modified since last review
	files := ListFiles(root, dir, extensions)
	for _, f := range files {
		absPath := filepath.Join(root, filepath.FromSlash(f))
		info, err := os.Stat(absPath)
		if err != nil {
			continue
		}
		if info.ModTime().Unix() > reviewedAt {
			return true
		}
	}

	// cooldown elapsed, even if no files changed
	return true
}
