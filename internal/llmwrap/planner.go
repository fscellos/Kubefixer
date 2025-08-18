package llmwrap

import (
	"context"
	"strconv"
	"strings"

	"github.com/tmc/langchaingo/llms"
)

type Planner struct {
	llm llms.Model
}

func NewPlannerFromAnalyzer(a *Analyzer) *Planner {
	return &Planner{llm: a.llm}
}

// ProposeKubectlCommands demande au LLM de générer une liste de commandes kubectl d’observation (get/describe/logs...) sans side-effects.
func (p *Planner) ProposeKubectlCommands(ctx context.Context, userQuery, currentFacts string, maxCount int) ([]string, error) {
	if p.llm == nil {
		return nil, nil
	}
	prompt := strings.Join([]string{
		"Tu agis comme un planificateur d’investigation Kubernetes.",
		"En te basant sur la demande utilisateur et les données déjà collectées, propose jusqu’à "+strconv.Itoa(maxCount)+" commandes kubectl STRICTEMENT en lecture seule (get, describe, logs, top, auth).",
		"Respecte ce format exact, une commande par ligne, sans texte autour.",
		"Exemples valides:",
		"kubectl describe pod mypod -n myns",
		"kubectl logs -n myns deploy/myapp --tail=400",
	}, " ")

	full := strings.Join([]string{
		prompt,
		"\n\nDemande utilisateur:\n" + userQuery,
		"\n\nDonnées déjà collectées (extraits):\n" + truncate(currentFacts, 12000),
	}, "")

	text, err := llms.GenerateFromSinglePrompt(ctx, p.llm, full)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(text, "\n")
	cmds := make([]string, 0, len(lines))
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if !strings.HasPrefix(l, "kubectl ") {
			continue
		}
		cmds = append(cmds, l)
	}
	return cmds, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n...TRONQUÉ...\n"
}