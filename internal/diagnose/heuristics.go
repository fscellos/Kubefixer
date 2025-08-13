package diagnose

import (
	"regexp"
	"strings"
)

type Finding struct {
	Title   string
	Detail  string
	Severity string // info|warning|error
}

// AnalyzeHeuristics inspecte le texte collecté pour signaler quelques problèmes courants.
func AnalyzeHeuristics(facts string) []Finding {
	factsLower := strings.ToLower(facts)
	findings := []Finding{}

	// 1) Pods CrashLoopBackOff / ImagePullBackOff / ErrImagePull
	if regexp.MustCompile(`crashloopbackoff|imagepullbackoff|errimagepull`).MatchString(factsLower) {
		findings = append(findings, Finding{
			Title:   "Pods en échec (CrashLoopBackOff / ImagePullBackOff)",
			Detail:  "Certains pods semblent en échec. Vérifiez l’image, les credentials de registry, les probes et les variables d’environnement.",
			Severity: "error",
		})
	}

	// 2) Service exposé mais Endpoints vides
	if regexp.MustCompile(`kind: Service[\s\S]*?\n[\s\S]*?Endpoints:[\s\S]*?\n\s*-\s*$`).MatchString(facts) || strings.Contains(factsLower, "endpoints: []") {
		findings = append(findings, Finding{
			Title:   "Service sans endpoints",
			Detail:  "Un ou plusieurs Services n’ont pas d’Endpoints. Le selector ne correspond peut-être à aucun Pod, ou les Pods ne sont pas prêts.",
			Severity: "warning",
		})
	}

	// 3) NetworkPolicy bloquante
	if strings.Contains(factsLower, "kind: networkpolicy") && (strings.Contains(factsLower, "egress:") || strings.Contains(factsLower, "ingress:")) {
		findings = append(findings, Finding{
			Title:   "NetworkPolicy potentiellement restrictive",
			Detail:  "Des NetworkPolicy existent. Vérifiez que les flux nécessaires (ingress/egress) sont bien autorisés.",
			Severity: "info",
		})
	}

	// 4) Istio AuthorizationPolicy avec DENY
	if strings.Contains(factsLower, "authorizationpolicy") && strings.Contains(factsLower, "action: deny") {
		findings = append(findings, Finding{
			Title:   "Istio AuthorizationPolicy en DENY",
			Detail:  "Une AuthorizationPolicy en DENY pourrait bloquer l’accès. Vérifiez les règles et la correspondance des principals/paths.",
			Severity: "warning",
		})
	}

	// 5) Events: Back-off, FailedScheduling, Timeout
	if regexp.MustCompile(`failedscheduling|back-off|timeout`).MatchString(factsLower) {
		findings = append(findings, Finding{
			Title:   "Événements d’échec dans le cluster",
			Detail:  "Les Events contiennent des erreurs (FailedScheduling/Back-off/Timeout). Inspectez les Nodes, quotas, ou contraintes (affinités/tolerations).",
			Severity: "warning",
		})
	}

	return findings
}