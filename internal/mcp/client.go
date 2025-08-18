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

// CallKubectl invoque l'outil "kubectl" en détectant le mode selon InvokePath.
func (c *Client) CallKubectl(ctx context.Context, command string) (string, error) {
	if strings.Contains(c.InvokePath, "/mcp") {
		return c.callKubectlMCP(ctx, command)
	}
	return c.callKubectlLegacy(ctx, command)
}

// callKubectlLegacy appelle un endpoint HTTP simple attendant { "command": "kubectl ..." }
func (c *Client) callKubectlLegacy(ctx context.Context, command string) (string, error) {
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

// callKubectlMCP parle JSON-RPC 2.0 et invoque l'outil "kubectl" via tools/call
func (c *Client) callKubectlMCP(ctx context.Context, command string) (string, error) {
	type rpcRequest struct {
		JSONRPC string      `json:"jsonrpc"`
		ID      any         `json:"id"`
		Method  string      `json:"method"`
		Params  interface{} `json:"params"`
	}
	type toolParams struct {
		Name      string                 `json:"name"`
		Arguments map[string]interface{} `json:"arguments"`
	}
	type rpcResponse struct {
		JSONRPC string `json:"jsonrpc"`
		ID      any    `json:"id"`
		Result  struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error *struct {
			Code    int         `json:"code"`
			Message string      `json:"message"`
			Data    interface{} `json:"data"`
		} `json:"error"`
	}

	reqObj := rpcRequest{
		JSONRPC: "2.0",
		ID:      time.Now().UnixNano(),
		Method:  "tools/call",
		Params: toolParams{
			Name: "kubectl",
			Arguments: map[string]interface{}{
				"command": command,
			},
		},
	}
	b, _ := json.Marshal(reqObj)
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

	// Tente NDJSON puis JSON standard
	bodyBytes, _ := io.ReadAll(resp.Body)
	bodyStr := string(bodyBytes)

	decoder := json.NewDecoder(strings.NewReader(bodyStr))
	var last rpcResponse
	for decoder.More() {
		var item rpcResponse
		if err := decoder.Decode(&item); err != nil {
			break
		}
		last = item
	}
	if last.JSONRPC == "" {
		_ = json.Unmarshal(bodyBytes, &last)
	}
	if last.Error != nil {
		return "", fmt.Errorf("MCP tools/call erreur %d: %s", last.Error.Code, last.Error.Message)
	}
	if len(last.Result.Content) > 0 {
		var sb strings.Builder
		for _, c := range last.Result.Content {
			if c.Type == "text" {
				sb.WriteString(c.Text)
			}
		}
		if sb.Len() > 0 {
			return sb.String(), nil
		}
	}
	return bodyStr, nil
}