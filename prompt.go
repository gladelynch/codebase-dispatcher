package main

import (
	"fmt"
	"strings"
)

// BuildPrompt fills the template with dynamic values.
func BuildPrompt(template, dir string, files []string, previousFindings string) string {
	var fileList string

	if len(files) > 0 {
		var b strings.Builder
		for _, f := range files {
			fmt.Fprintf(&b, "- %s\n", f)
		}
		fileList = b.String()
	}

	result := template
	result = strings.ReplaceAll(result, "{{DIR}}", dir)
	result = strings.ReplaceAll(result, "{{FILES}}", fileList)
	result = strings.ReplaceAll(result, "{{PREVIOUS_FINDINGS}}", previousFindings)

	result = removeEmptySections(result)

	return result
}

// removeEmptySections strips markdown sections where the placeholder was empty.
func removeEmptySections(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	i := 0
	for i < len(lines) {
		// detect a heading followed by only blank lines until next heading or EOF
		if strings.HasPrefix(lines[i], "## ") {
			j := i + 1
			allBlank := true
			for j < len(lines) && !strings.HasPrefix(lines[j], "## ") {
				if strings.TrimSpace(lines[j]) != "" {
					allBlank = false
					break
				}
				j++
			}
			if allBlank {
				i = j
				continue
			}
		}
		out = append(out, lines[i])
		i++
	}
	return strings.Join(out, "\n")
}
