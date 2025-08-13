package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"k8sdiag/internal/diagnose"
	"k8sdiag/internal/llmwrap"
	"k8sdiag/internal/mcp"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Lancer l’agent IA interactif",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		// Config MCP
		baseURL := viper.GetString("mcp.base_url")
		ssePath := viper.GetString("mcp.sse_path")
		invokePath := viper.GetString("mcp.invoke_path")
		authToken := viper.GetString("mcp.auth_token")

		client := mcp.NewClient(baseURL, ssePath, invokePath, authToken)

		// Démarrer SSE en arrière-plan
		cancelSSE, err := client.StartSSE(ctx, func(line string) {
			fmt.Printf("[MCP] %s\n", strings.TrimSpace(line))
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Impossible de démarrer SSE (%v). Continuer sans flux temps réel...\n", err)
		} else {
			defer cancelSSE()
		}

		fmt.Print("Entrez votre demande (français): ")
		reader := bufio.NewReader(os.Stdin)
		query, _ := reader.ReadString('\n')
		query = strings.TrimSpace(query)
		if query == "" {
			fmt.Println("Aucune demande saisie. Fin.")
			return nil
		}

		fmt.Println("Collecte des diagnostics Kubernetes via MCP...")
		collectCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		facts, err := diagnose.CollectMinimalFacts(collectCtx, client)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erreur de collecte: %v\n", err)
		}

		// Préparer LLM
		provider := viper.GetString("llm.provider")
		apiKey := viper.GetString("llm.api_key")
		base := viper.GetString("llm.base_url")
		model := viper.GetString("llm.model")
		analyzer, err := llmwrap.NewAnalyzer(provider, apiKey, base, model)
		if err != nil {
			return fmt.Errorf("initialisation LLM: %w", err)
		}

		fmt.Println("Analyse par le LLM...")
		answer, err := analyzer.Analyze(collectCtx, query, facts)
		if err != nil {
			return fmt.Errorf("échec d’analyse LLM: %w", err)
		}

		fmt.Println()
		fmt.Println("==== Diagnostic proposé ====")
		fmt.Println(answer)
		fmt.Println("============================")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}