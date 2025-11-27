# ------------------------------------------
# Stage 1: Build Olla binary (Production)
# ------------------------------------------
FROM golang:1.25-bookworm AS builder

# Install build dependencies
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        git ca-certificates tzdata bash && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Set Go proxy to avoid network issues
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=off

# Copy Go modules and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Tidy modules and build binary
RUN go mod tidy
RUN go build -o olla .

# ------------------------------------------
# Stage 2: Runtime (Prod + Dev Compatible)
# ------------------------------------------
FROM golang:1.25-bookworm

# Runtime dependencies (with Go for Air hot reload)
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        ca-certificates tzdata bash git && \
    rm -rf /var/lib/apt/lists/*


ENV GOPROXY=https://goproxy.cn,direct

# Install Air for hot reload
RUN go install github.com/air-verse/air@latest
# RUN go install github.com/cosmtrek/air@latest


# Create user and working directory
RUN useradd -m olla && mkdir -p /app && chown -R olla:olla /app
USER olla
WORKDIR /app

# Copy production binary
COPY --from=builder /app/olla /usr/local/bin/olla

# Copy source code (needed for dev mode / Air)
COPY --chown=olla:olla . .

# Expose API and pprof ports
EXPOSE 40114 19841

# Default mode = production
ENV MODE=prod

# Entrypoint:
# - Production: run compiled binary
# - Development: run Air for hot reload
ENTRYPOINT ["/bin/bash", "-c", "\
    if [ \"$MODE\" = \"dev\" ]; then \
        echo \"🚀 Dev mode: running Air for hot reload\"; \
        air; \
    else \
        echo \"🚀 Production mode: running built binary\"; \
        olla; \
    fi \
"]
