FROM node:22-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
    git \
    curl \
    jq \
    ca-certificates \
    build-essential \
    python3 \
    python3-pip \
 && rm -rf /var/lib/apt/lists/*

RUN corepack enable \
 && npm install -g @anthropic-ai/claude-code typescript ts-node

RUN userdel -r node \
 && useradd --create-home --shell /bin/bash --uid 1000 claude

USER claude
WORKDIR /workspace
ENV CLAUDE_CONFIG_DIR=/home/claude/.claude
ENTRYPOINT ["claude"]
