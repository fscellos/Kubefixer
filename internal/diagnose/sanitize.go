package diagnose

import (
	"regexp"
	"strings"
)

var (
	// Autoriser uniquement ces verbes kubectl
	allowedVerbs = regexp.MustCompile(`^kubectl\s+(get|describe|logs|top|api-resources|api-versions|version|cluster-info|auth)\b`)
	// Interdire opérateurs shell et redirections
	dangerousTokens = regexp.MustCompile(`[|;&` + "`" + `]|\$\(|>\s|<\s|\n`) // interdit pipes, ;, &, backticks, $(, redirections
	// Interdire verbes destructifs/écriture
	blockedWords = regexp.MustCompile(`\b(apply|delete|patch|edit|scale|rollout|cordon|uncordon|drain|taint|label|annotate|create|replace|expose|autoscale|set|cp|exec)\b`)
)

// FilterKubectlCommands renvoie (valides, rejetées)
func FilterKubectlCommands(commands []string) ([]string, []string) {
	valid := make([]string, 0, len(commands))
	rejected := make([]string, 0)
	seen := map[string]struct{}{}
	for _, c := range commands {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if !strings.HasPrefix(c, "kubectl ") {
			rejected = append(rejected, c)
			continue
		}
		if dangerousTokens.MatchString(c) || blockedWords.MatchString(c) || !allowedVerbs.MatchString(c) {
			rejected = append(rejected, c)
			continue
		}
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		valid = append(valid, c)
	}
	return valid, rejected
}