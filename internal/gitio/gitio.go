package gitio

import (
	"os/exec"
	"path/filepath"
	"strings"
)

func ChangedFiles(root, since string) ([]string, error) {
	if since == "" {
		since = "HEAD"
	}
	cmd := exec.Command("git", "diff", "--name-only", since)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		cmd = exec.Command("git", "diff", "--name-only", "--cached")
		cmd.Dir = root
		out, err = cmd.Output()
		if err != nil {
			return nil, err
		}
	}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		files = append(files, filepath.ToSlash(line))
	}
	unstaged := exec.Command("git", "diff", "--name-only")
	unstaged.Dir = root
	if uout, err := unstaged.Output(); err == nil {
		seen := make(map[string]bool)
		for _, f := range files {
			seen[f] = true
		}
		for _, line := range strings.Split(string(uout), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !seen[line] {
				files = append(files, filepath.ToSlash(line))
			}
		}
	}
	return files, nil
}

func DiffSymbols(root, file, since string) ([]string, error) {
	if since == "" {
		since = "HEAD"
	}
	cmd := exec.Command("git", "diff", since, "--", file)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	symbols := make(map[string]bool)
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "+export ") || strings.HasPrefix(line, "+export function ") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				symbols[parts[2]] = true
			}
		}
		if strings.HasPrefix(line, "+") && strings.Contains(line, "export") {
			for _, token := range strings.Fields(strings.TrimPrefix(line, "+")) {
				if token != "export" && token != "function" && token != "const" && token != "class" {
					token = strings.Trim(token, "{},;")
					if token != "" {
						symbols[token] = true
					}
				}
			}
		}
	}
	if len(symbols) == 0 {
		return nil, nil
	}
	result := make([]string, 0, len(symbols))
	for s := range symbols {
		result = append(result, s)
	}
	return result, nil
}
