# Dockerfile pour MCP Kubernetes + AWS CLI
FROM ghcr.io/feiskyer/mcp-kubernetes-server:latest

RUN pip install --upgrade pip && \
    pip install --no-cache-dir awscli

# Ajouter ~/.local/bin au PATH pour que aws soit trouvable
ENV PATH="/home/mcp/.local/bin:${PATH}"

# Définir le point d'entrée (comme l'image d'origine)
ENTRYPOINT ["/usr/local/bin/python3", "-m", "mcp_kubernetes_server.main","--transport", "sse"]
