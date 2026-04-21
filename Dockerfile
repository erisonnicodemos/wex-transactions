# Stage 1 — Build
# Full Go toolchain only for compilation. Never reaches the final image.
FROM golang:1.22-alpine AS build

WORKDIR /app

# Download dependencies first — Docker layer cache means this only reruns
# when go.mod or go.sum change, not on every source change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 — pure Go build using modernc.org/sqlite (no GCC required).
# This produces a statically linked binary with no external C dependencies.
RUN CGO_ENABLED=0 GOOS=linux go build -o wex-transactions ./cmd/api

# Stage 2 — Runtime
# Distroless/static for a CGO_ENABLED=0 binary — smallest possible image (~5MB).
# No shell, no package manager, no attack surface.
FROM gcr.io/distroless/static:nonroot

WORKDIR /app

COPY --from=build /app/wex-transactions .

EXPOSE 8080

ENTRYPOINT ["./wex-transactions"]
