FROM golang:1.23-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
    git \
    curl \
    jq \
    ca-certificates \
    build-essential \
    python3 \
    python3-pip \
    gnupg \
 && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
 && apt-get install -y --no-install-recommends nodejs \
 && rm -rf /var/lib/apt/lists/*

RUN npm install -g @anthropic-ai/claude-code

# GOTOOLCHAIN=auto lets `go install` fetch a newer toolchain when a tool
# (e.g. recent gopls) requires Go > 1.23. The base image sets it to `local`.
RUN GOTOOLCHAIN=auto go install golang.org/x/tools/gopls@latest \
 && GOTOOLCHAIN=auto go install github.com/go-delve/delve/cmd/dlv@latest

RUN useradd --create-home --shell /bin/bash --uid 1000 claude \
 && chown -R claude:claude /go /home/claude

USER claude
WORKDIR /workspace
ENV CLAUDE_CONFIG_DIR=/home/claude/.claude
ENV GOPATH=/go
ENV PATH=/go/bin:$PATH
ENTRYPOINT ["claude"]
