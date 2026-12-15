package main

import (
	"fmt"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
)

func isNumericProject(project string) bool {
	if project == "" {
		return false
	}
	_, err := strconv.Atoi(project)
	return err == nil
}

func encodeProject(project string) string {
	project = normalizeProject(project)
	if project == "" {
		return ""
	}
	if isNumericProject(project) {
		return project
	}
	return url.PathEscape(project)
}

func (c *Client) projectPath(suffix string) (string, error) {
	project := normalizeProject(c.project)
	if project == "" {
		return "", fmt.Errorf("project is required: set PEGG_GITLAB_PROJECT or plugins.options.gitlab.project (numeric id or group/project)")
	}
	return "/projects/" + encodeProject(project) + suffix, nil
}

func projectFromRepoValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.Contains(value, "://") || strings.HasPrefix(value, "git@") {
		return projectFromRemoteURL(value)
	}
	looksLikePath := strings.HasPrefix(value, "/") || strings.HasPrefix(value, ".") || strings.HasPrefix(value, "~") || !strings.Contains(value, "/")
	if looksLikePath {
		if remote := gitRemoteURLFor(value); remote != "" {
			if project := projectFromRemoteURL(remote); project != "" {
				return project
			}
		}
		if strings.HasPrefix(value, "/") || strings.HasPrefix(value, ".") || strings.HasPrefix(value, "~") {
			return ""
		}
	}
	return normalizeProject(value)
}

func gitRemoteURLFor(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return ""
	}
	if out, err := exec.Command("git", "-C", dir, "remote", "get-url", "origin").Output(); err == nil {
		if remote := strings.TrimSpace(string(out)); remote != "" {
			return remote
		}
	}
	out, err := exec.Command("git", "-C", dir, "remote").Output()
	if err != nil {
		return ""
	}
	for _, name := range strings.Fields(string(out)) {
		if remote, err := exec.Command("git", "-C", dir, "remote", "get-url", name).Output(); err == nil {
			if value := strings.TrimSpace(string(remote)); value != "" {
				return value
			}
		}
	}
	return ""
}

func projectFromRemoteURL(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(raw, ".git")
	if raw == "" {
		return ""
	}
	path := raw
	if strings.HasPrefix(raw, "git@") {
		idx := strings.Index(raw, ":")
		if idx < 0 {
			return ""
		}
		path = raw[idx+1:]
	} else if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil {
			return ""
		}
		path = parsed.Path
	}
	path = strings.Trim(path, "/")
	if path == "" {
		return ""
	}
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return ""
	}
	return strings.Join(parts, "/")
}

func labelsQuery(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parts := strings.Split(value, ",")
	labels := make([]string, 0, len(parts))
	for _, part := range parts {
		if label := strings.TrimSpace(part); label != "" {
			labels = append(labels, label)
		}
	}
	return strings.Join(labels, ",")
}
