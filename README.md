# k8sdiag – Agent IA CLI pour diagnostiquer Kubernetes (FR)

k8sdiag est une application CLI en Go (Cobra/Viper) qui interagit avec un serveur MCP Kubernetes via SSE pour collecter des signaux (pods, services, Istio, NetworkPolicy, AuthN/Z, logs) et produit un diagnostic en français grâce à LangChainGo et un LLM externe OpenAI‑compatible.

## Fonctionnalités

- Collecte d’indices via un serveur MCP Kubernetes (ex. pods, services, CRD Istio, NetworkPolicy, AuthN/Z, logs ingressgateway)
- Communication SSE avec le serveur pour afficher les événements en temps réel
- Analyse IA en français (prompt ingénierie intégrée) via LangChainGo
- CLI interactive (invite utilisateur) et configuration flexible (Viper/Cobra)
- Extensible: exécutez d’autres commandes kubectl (pods non-Istio, CRD custom, logs de n’importe quel pod)
- Planification automatique: l’agent propose et exécute des commandes d’observation non destructives pour enrichir le diagnostic
- Heuristiques locales: détection de symptômes courants (CrashLoopBackOff, Services sans Endpoints, Events d’échec, règles Istio/NetworkPolicy restrictives)

## Serveur MCP Kubernetes recommandé

- "kubernetes-mcp-server" du projet Containers, qui expose des outils de type `kubectl` et un flux SSE: voir la documentation du dépôt [`containers/kubernetes-mcp-server`](https://github.com/containers/kubernetes-mcp-server).
- À défaut, tout serveur MCP compatible SSE offrant un outil distant équivalent à `kubectl` (endpoint HTTP pour l’invocation d’outil et endpoint SSE pour les événements) conviendra. Paramétrez simplement `mcp.base_url`, `mcp.sse_path` et `mcp.invoke_path`.

Note: Exemples pour démarrer le serveur officiel via l'image upstream:

### Docker (local kubeconfig)
```sh
docker run -d --rm --name kubernetes-mcp-server \
  -p 8080:8080 \
  -v $HOME/.kube/config:/kube/config:ro \
  -e KUBECONFIG=/kube/config \
  ghcr.io/containers/kubernetes-mcp-server:latest
```

### Podman
```sh
podman run -d --rm --name kubernetes-mcp-server \
  -p 8080:8080 \
  -v $HOME/.kube/config:/kube/config:ro \
  -e KUBECONFIG=/kube/config \
  ghcr.io/containers/kubernetes-mcp-server:latest
```

### Docker Compose
```yaml
services:
  mcp:
    image: ghcr.io/containers/kubernetes-mcp-server:latest
    container_name: kubernetes-mcp-server
    ports:
      - "8080:8080"
    environment:
      - KUBECONFIG=/kube/config
    volumes:
      - $HOME/.kube/config:/kube/config:ro
    restart: unless-stopped
```

### Kubernetes (Deployment + Service)
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: kubernetes-mcp-server
spec:
  replicas: 1
  selector:
    matchLabels:
      app: kubernetes-mcp-server
  template:
    metadata:
      labels:
        app: kubernetes-mcp-server
    spec:
      containers:
        - name: mcp
          image: ghcr.io/containers/kubernetes-mcp-server:latest
          ports:
            - containerPort: 8080
          env:
            - name: KUBECONFIG
              value: /kube/config
          volumeMounts:
            - name: kubeconfig
              mountPath: /kube/config
              readOnly: true
      volumes:
        - name: kubeconfig
          secret:
            secretName: kubeconfig-secret
---
apiVersion: v1
kind: Service
metadata:
  name: kubernetes-mcp-server
spec:
  selector:
    app: kubernetes-mcp-server
  ports:
    - name: http
      port: 8080
      targetPort: 8080
```
Note: dans l’exemple Kubernetes, fournissez un `Secret` nommé `kubeconfig-secret` contenant votre `config` kubeconfig.

## LLM externe (jetons gratuits)

Par défaut, l’application est configurée pour un fournisseur OpenAI‑compatible avec une base URL personnalisable. Recommandations avec gratuités:

- Groq (OpenAI‑compatible): base URL `https://api.groq.com/openai/v1`, modèles comme `mixtral-8x7b-32768`. Groq propose des jetons gratuits (quotas variables) pour démarrer.
- OpenRouter (OpenAI‑compatible): base URL `https://openrouter.ai/api/v1` avec options de modèles (souvent des niveaux gratuits/promo).

Vous pouvez aussi utiliser OpenAI direct ou Ollama local.

### Utiliser Ollama en local (Docker)

Exécutez un serveur Ollama compatible OpenAI localement via Docker:

```bash
docker run -d --name ollama -p 11434:11434 -v ollama:/root/.ollama ollama/ollama:latest
```

Téléchargez un modèle (ex: `llama3.1:8b`), puis servez l’API OpenAI‑compatible:

```bash
docker exec -it ollama ollama pull llama3.1:8b
```

Configuration pour `k8sdiag`:

- Flags/Config:
  - `--llm.provider ollama` (ou `llm.provider: "ollama"`)
  - `--llm.base_url http://localhost:11434/v1` (défaut déjà appliqué si provider=ollama)
  - `--llm.model llama3.1:8b-instruct`
  - `--llm.api_key` peut rester vide pour Ollama

Exemple :

```bash
./k8sdiag run \
  --llm.provider ollama \
  --llm.model "llama3.1:8b-instruct"
```

Note: Ollama expose `http://localhost:11434/v1` compatible avec les clients OpenAI. Assurez-vous que la machine locale est accessible depuis l’hôte où vous lancez `k8sdiag`.

## Installation

1. Prérequis:
   - Go >= 1.21
   - Accès réseau au serveur MCP (HTTP/SSE)
   - Une clé API LLM (Groq/OpenRouter/OpenAI) si vous utilisez un fournisseur distant

2. Cloner et compiler:

```bash
cd /workspace
go mod tidy
go build -o k8sdiag
```

## Configuration

Par défaut, les flags Cobra sont bindés à Viper et lisent aussi les variables d’environnement préfixées `K8SDIAG_`.

Exemple `config.yaml`:

```yaml
mcp:
  base_url: "http://localhost:8080"
  sse_path: "/v1/events"
  invoke_path: "/v1/tools/kubectl"
  auth_token: ""
llm:
  provider: "groq"        # groq | openrouter | openai | ollama
  api_key: "${GROQ_API_KEY}"
  base_url: "https://api.groq.com/openai/v1"
  model: "mixtral-8x7b-32768"
```

Variables d’environnement utiles:

- `K8SDIAG_MCP_BASE_URL`, `K8SDIAG_MCP_SSE_PATH`, `K8SDIAG_MCP_INVOKE_PATH`, `K8SDIAG_MCP_AUTH_TOKEN`
- `K8SDIAG_LLM_PROVIDER`, `K8SDIAG_LLM_API_KEY`, `K8SDIAG_LLM_BASE_URL`, `K8SDIAG_LLM_MODEL`

## Utilisation

- Lancer l’agent interactif:

```bash
./k8sdiag run --config ./config.yaml
```

- Ajouter des commandes kubectl personnalisées (répéter le flag):

- Planification automatique (activée par défaut):

```bash
./k8sdiag run --auto-plan --plan-steps 2 --plan-max 5
```

```bash
./k8sdiag run \
  --kubectl "kubectl get events -A --sort-by=.lastTimestamp" \
  --kubectl "kubectl logs -n my-ns deploy/my-api --tail=500"
```

- Ajuster la quantité de logs par défaut:

```bash
./k8sdiag run --logs-tail 200
```

- Saisir votre demande (exemples):
  - "Mon application Istio n’est pas accessible depuis l’extérieur"
  - "Timeout depuis le gateway, que vérifier ?"

- Flags utiles:
  - `--mcp.base_url`, `--mcp.sse_path`, `--mcp.invoke_path`, `--mcp.auth_token`
  - `--llm.provider`, `--llm.base_url`, `--llm.model`, `--llm.api_key`

- Variables d’environnement (`K8SDIAG_*`) surchargent la config ou les flags.

- Flux attendu:
  1. Connexion SSE au serveur MCP (si disponible) et affichage des événements
  2. Invite pour saisir la demande utilisateur en français
  3. Collecte de faits via l’outil kubectl du MCP (pods, services, endpoints, events, CRD, logs)
  4. (Optionnel) Planification automatique: itérations de collecte supplémentaire en lecture seule
  5. (Optionnel) Heuristiques locales: indices de problèmes courants affichés immédiatement
  6. Analyse IA et rendu d’un diagnostic structuré avec étapes de validation et corrections proposées

Pendant l’exécution, les événements SSE du serveur MCP sont affichés. L’agent collecte des faits via des commandes (kubectl) côté serveur MCP, puis un diagnostic et des actions proposées sont imprimés.

## Notes d’intégration MCP

- L’invocation d’outil est configurée via `mcp.invoke_path` et envoie un JSON `{ "command": "kubectl ..." }` au serveur MCP.
- Adaptez ces chemins si votre serveur MCP expose une forme différente (ex: endpoint `tools/call` avec nom d’outil et arguments). L’application est volontairement générique.

## Sécurité

- Stockez vos clés LLM dans des variables d’environnement ou un secret manager.
- Protégez l’accès au serveur MCP avec un jeton et des contrôles réseau.

## Licence

MIT