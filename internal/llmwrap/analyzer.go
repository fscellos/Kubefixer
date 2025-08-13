package llmwrap

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

type Analyzer struct {
	llm   llms.Model
	model string
}

func NewAnalyzer(provider, apiKey, baseURL, model string) (*Analyzer, error) {
	opts := []openai.Option{}
	if apiKey != "" {
		opts = append(opts, openai.WithToken(apiKey))
	}
	if baseURL == "" {
		switch strings.ToLower(provider) {
		case "groq":
			baseURL = "https://api.groq.com/openai/v1"
		case "openrouter":
			baseURL = "https://openrouter.ai/api/v1"
		case "ollama":
			baseURL = "http://localhost:11434/v1"
		case "openai":
			baseURL = "https://api.openai.com/v1"
		}
	}
	if baseURL != "" {
		opts = append(opts, openai.WithBaseURL(baseURL))
	}
	if model != "" {
		opts = append(opts, openai.WithModel(model))
	}
	m, err := openai.New(opts...)
	if err != nil {
		return nil, err
	}
	return &Analyzer{llm: m, model: model}, nil
}

// Analyze prend la question utilisateur et les faits collectés et retourne un diagnostic en français.
func (a *Analyzer) Analyze(ctx context.Context, userQuery, facts string) (string, error) {
	if a.llm == nil {
		return "", errors.New("LLM non initialisé")
	}

	system := strings.Join([]string{
		"Tu es un expert DevOps francophone spécialisé Kubernetes/Istio.",
		"Analyse les informations collectées (pods, services, Istio, NetworkPolicy, AuthN/Z, logs) et réponds en français.",
		"Donne un diagnostic probable, puis des vérifications ciblées et des solutions concrètes (commandes kubectl, corrections YAML).",
		"Sois synthétique et structuré. Mentionne les ressources concernées (namespace/nom).",
	}, " ")

	prompt := fmt.Sprintf("%s\n\nProblème utilisateur:\n%s\n\nFaits collectés (extraits):\n%s\n\nFournis: 1) Diagnostic probable 2) Hypothèses alternatives 3) Étapes de validation 4) Corrections proposées.", system, userQuery, facts)

	text, err := llms.GenerateFromSinglePrompt(ctx, a.llm, prompt)
	if err != nil {
		return "", err
	}
	return text, nil
}