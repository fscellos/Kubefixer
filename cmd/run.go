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

var (
	logsTail int
	userKubectl []string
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
		collectCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
		facts, err := diagnose.CollectMinimalFacts(collectCtx, client, logsTail)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erreur de collecte: %v\n", err)
		}

		// Exécuter des commandes kubectl supplémentaires fournies par l’utilisateur
		if len(userKubectl) > 0 {
			var b strings.Builder
			b.WriteString(facts)
			for _, c := range userKubectl {
				c = strings.TrimSpace(c)
				if c == "" {
					continue
				}
				b.WriteString("\n### Commande utilisateur\n$ ")
				b.WriteString(c)
				b.WriteString("\n")
				out, err := client.CallKubectl(collectCtx, c)
				if err != nil {
					b.WriteString("Erreur: ")
					b.WriteString(err.Error())
					b.WriteString("\n")
				} else {
					const max = 30000
					if len(out) > max {
						out = out[:max] + "\n...TRONQUÉ...\n"
					}
					b.WriteString(out)
					b.WriteString("\n")
				}
			}
			facts = b.String()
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

	runCmd.Flags().IntVar(&logsTail, "logs-tail", 400, "Nombre de lignes de logs à récupérer par défaut")
	runCmd.Flags().StringArrayVar(&userKubectl, "kubectl", nil, "Commande(s) kubectl additionnelle(s) à exécuter via MCP (répéter le flag)")
}