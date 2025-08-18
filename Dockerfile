# Dockerfile (exemple) pour exécuter un serveur MCP Kubernetes + AWS CLI
# Note: ce projet recommande désormais le serveur Flux159/mcp-server-kubernetes.
# Adaptez l'image/entrypoint à celle de Flux159 si vous utilisez ce container pour vos tests locaux.
FROM ghcr.io/feiskyer/mcp-kubernetes-server:latest

RUN pip install --upgrade pip && \
    pip install --no-cache-dir awscli

# Ajouter ~/.local/bin au PATH pour que aws soit trouvable
ENV PATH="/home/mcp/.local/bin:${PATH}"

# Définir le point d'entrée (comme l'image d'origine)
# Si vous basculez vers Flux159/mcp-server-kubernetes, remplacez l'entrypoint ci-dessous par celui documenté dans ce dépôt.
ENTRYPOINT ["/usr/local/bin/python3", "-m", "mcp_kubernetes_server.main","--transport", "sse"]
