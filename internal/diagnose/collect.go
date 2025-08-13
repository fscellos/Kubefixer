package diagnose

import (
	"context"
	"strings"

	"k8sdiag/internal/mcp"
)

// CollectMinimalFacts exécute quelques requêtes kubectl via MCP pour constituer un contexte d’analyse.
func CollectMinimalFacts(ctx context.Context, client *mcp.Client) (string, error) {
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
		{"Ingress (tous namespaces)", "kubectl get ingress -A -o yaml"},
		{"Istio Gateway", "kubectl get gateway.networking.istio.io -A -o yaml"},
		{"Istio VirtualService", "kubectl get virtualservice.networking.istio.io -A -o yaml"},
		{"Istio DestinationRule", "kubectl get destinationrule.networking.istio.io -A -o yaml"},
		{"Istio AuthorizationPolicy", "kubectl get authorizationpolicy.security.istio.io -A -o yaml"},
		{"Istio RequestAuthentication", "kubectl get requestauthentication.security.istio.io -A -o yaml"},
		{"NetworkPolicy", "kubectl get networkpolicy -A -o yaml"},
		{"Logs istio-ingressgateway (dernier 400 lignes)", "kubectl logs -n istio-system deploy/istio-ingressgateway --tail=400"},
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
		// Troncature simple pour éviter des prompts trop volumineux
		const max = 30000
		if len(out) > max {
			out = out[:max] + "\n...TRONQUÉ...\n"
		}
		b.WriteString(out)
		b.WriteString("\n")
	}

	return b.String(), nil
}