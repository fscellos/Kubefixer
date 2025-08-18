package diagnose

import (
	"context"
	"fmt"
	"strings"

	"k8sdiag/internal/mcp"
)

// CollectMinimalFacts exécute quelques requêtes kubectl via MCP pour constituer un contexte d’analyse.
func CollectMinimalFacts(ctx context.Context, client *mcp.Client, logsTail int) (string, error) {
	var b strings.Builder

	appendCmd := func(title, cmd string) {
		b.WriteString("\n### ")
		b.WriteString(title)
		b.WriteString("\n$ ")
		b.WriteString(cmd)
		b.WriteString("\n")
	}

	queries := []struct{ title, cmd string }{
		{"Pods (tous namespaces)", "kubectl get pods -A -o wide"},
		{"Services (tous namespaces)", "kubectl get svc -A -o wide"},
		{"Endpoints (tous namespaces)", "kubectl get endpoints -A -o yaml"},
		{"Ingress (tous namespaces)", "kubectl get ingress -A -o yaml"},
		{"Events (tous namespaces)", "kubectl get events -A --sort-by=.lastTimestamp"},
		{"Istio Gateway", "kubectl get gateway.networking.istio.io -A -o yaml"},
		{"Istio VirtualService", "kubectl get virtualservice.networking.istio.io -A -o yaml"},
		{"Istio DestinationRule", "kubectl get destinationrule.networking.istio.io -A -o yaml"},
		{"Istio AuthorizationPolicy", "kubectl get authorizationpolicy.security.istio.io -A -o yaml"},
		{"Istio RequestAuthentication", "kubectl get requestauthentication.security.istio.io -A -o yaml"},
		{"NetworkPolicy", "kubectl get networkpolicy -A -o yaml"},
	}

	for _, q := range queries {
		appendCmd(q.title, q.cmd)
		out, err := client.CallKubectl(ctx, q.cmd)
		if err != nil {
			b.WriteString("Erreur: ")
			b.WriteString(err.Error())
			b.WriteString("\n")
			continue
		}
		const max = 30000
		if len(out) > max {
			out = out[:max] + "\n...TRONQUÉ...\n"
		}
		b.WriteString(out)
		b.WriteString("\n")
	}

	// Logs ingressgateway par défaut (si présent)
	cmd := fmt.Sprintf("kubectl logs -n istio-system deploy/istio-ingressgateway --tail=%d", logsTail)
	appendCmd("Logs istio-ingressgateway", cmd)
	out, err := client.CallKubectl(ctx, cmd)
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

	return b.String(), nil
}