package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL    string
	SSEPath    string
	InvokePath string
	AuthToken  string
	HTTP       *http.Client
}

func NewClient(baseURL, ssePath, invokePath, authToken string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		SSEPath:    ssePath,
		InvokePath: invokePath,
		AuthToken:  authToken,
		HTTP:       &http.Client{Timeout: 60 * time.Second},
	}
}

// StartSSE se connecte à la source SSE (si disponible) et envoie chaque ligne brute au callback.
// Retourne une fonction d’annulation pour fermer la connexion.
func (c *Client) StartSSE(ctx context.Context, onLine func(string)) (func(), error) {
	url := c.BaseURL + c.SSEPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return func() {}, err
	}
	if c.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.AuthToken)
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return func() {}, err
	}
	if resp.StatusCode >= 300 {
		_ = resp.Body.Close()
		return func() {}, fmt.Errorf("SSE %s renvoie %d", url, resp.StatusCode)
	}

	cancelCh := make(chan struct{})
	go func() {
		defer resp.Body.Close()
		reader := bufio.NewReader(resp.Body)
		for {
			select {
			case <-cancelCh:
				return
			default:
				line, err := reader.ReadString('\n')
				if err != nil {
					if err == io.EOF {
						return
					}
					return
				}
				if onLine != nil {
					onLine(line)
				}
			}
		}
	}()

	cancel := func() { close(cancelCh) }
	return cancel, nil
}

// CallKubectl invoque un outil MCP "kubectl" via HTTP POST sur InvokePath avec { command }.
// La forme exacte dépend du serveur MCP. Cette méthode est générique et configurable.
func (c *Client) CallKubectl(ctx context.Context, command string) (string, error) {
	payload := map[string]any{
		"command": command,
	}
	b, _ := json.Marshal(payload)
	url := c.BaseURL + c.InvokePath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.AuthToken)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		data, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("MCP %s renvoie %d: %s", url, resp.StatusCode, string(data))
	}
	data, _ := io.ReadAll(resp.Body)
	return string(data), nil
}