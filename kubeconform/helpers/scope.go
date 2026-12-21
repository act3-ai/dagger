package helpers

import (
	"path"
	"strings"
)

// FilterByScope filters roots using bare include patterns and "!"-prefixed exclude patterns.
func FilterByScope(roots, patterns []string) []string {
	if len(patterns) == 0 {
		return roots
	}

	var includes, excludes []string
	for _, raw := range patterns {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		if strings.HasPrefix(p, "!") {
			excludes = append(excludes, cleanScopePattern(strings.TrimPrefix(p, "!")))
		} else {
			includes = append(includes, cleanScopePattern(p))
		}
	}

	// A list of only exclusions starts from all discovered roots.
	if len(includes) == 0 {
		includes = []string{"**"}
	}

	out := make([]string, 0, len(roots))
	for _, r := range roots {
		r = cleanScopePattern(r)

		// Excludes win regardless of order.
		excluded := false
		for _, ex := range excludes {
			if matchesScope(ex, r) {
				excluded = true
				break
			}
		}
		if excluded {
			continue
		}

		for _, inc := range includes {
			if matchesScope(inc, r) {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

func cleanScopePattern(p string) string {
	p = strings.TrimPrefix(p, "./")
	p = strings.Trim(p, "/")
	if p == "" {
		return "."
	}
	return path.Clean(p)
}

func matchesScope(pattern, target string) bool {
	if pattern == "*" || pattern == "**" || pattern == "." {
		return true
	}
	prefix := strings.TrimSuffix(pattern, "/**")
	return target == prefix || strings.HasPrefix(target, prefix+"/")
}
