package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
)

var rootCmd = &cobra.Command{
	Use:   "k8sdiag",
	Short: "Agent IA CLI pour diagnostiquer des clusters Kubernetes",
	Long:  "k8sdiag est une application CLI en français qui interagit avec un serveur MCP Kubernetes pour diagnostiquer des problèmes (Istio, logs, NetworkPolicy, AuthN/Z, etc.) et proposer des pistes de résolution.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "Chemin vers un fichier de configuration (yaml/json/toml)")

	// Flags MCP
	rootCmd.PersistentFlags().String("mcp.base_url", "http://localhost:8080", "URL de base du serveur MCP Kubernetes")
	rootCmd.PersistentFlags().String("mcp.sse_path", "/sse", "Chemin SSE sur le serveur MCP")
	rootCmd.PersistentFlags().String("mcp.invoke_path", "/tools/kubectl", "Chemin HTTP pour invoquer l’outil kubectl du MCP")
	rootCmd.PersistentFlags().String("mcp.auth_token", "", "Jeton d’authentification pour le serveur MCP (si requis)")

	// Flags LLM
	rootCmd.PersistentFlags().String("llm.provider", "groq", "Fournisseur LLM: groq | openrouter | openai | ollama")
	rootCmd.PersistentFlags().String("llm.api_key", "", "Clé API du LLM (peut aussi venir d’une variable d’environnement)")
	rootCmd.PersistentFlags().String("llm.base_url", "", "Base URL OpenAI-compatible (groq: https://api.groq.com/openai/v1, openrouter: https://openrouter.ai/api/v1)")
	rootCmd.PersistentFlags().String("llm.model", "llama-3.1-70b-versatile", "Nom du modèle (ex: llama-3.1-70b-versatile pour Groq)")

	// Bind à Viper
	_ = viper.BindPFlag("mcp.base_url", rootCmd.PersistentFlags().Lookup("mcp.base_url"))
	_ = viper.BindPFlag("mcp.sse_path", rootCmd.PersistentFlags().Lookup("mcp.sse_path"))
	_ = viper.BindPFlag("mcp.invoke_path", rootCmd.PersistentFlags().Lookup("mcp.invoke_path"))
	_ = viper.BindPFlag("mcp.auth_token", rootCmd.PersistentFlags().Lookup("mcp.auth_token"))
	_ = viper.BindPFlag("llm.provider", rootCmd.PersistentFlags().Lookup("llm.provider"))
	_ = viper.BindPFlag("llm.api_key", rootCmd.PersistentFlags().Lookup("llm.api_key"))
	_ = viper.BindPFlag("llm.base_url", rootCmd.PersistentFlags().Lookup("llm.base_url"))
	_ = viper.BindPFlag("llm.model", rootCmd.PersistentFlags().Lookup("llm.model"))

	// Env vars
	viper.SetEnvPrefix("K8SDIAG")
	viper.AutomaticEnv()
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.AddConfigPath(".")
	}
	_ = viper.ReadInConfig()
}