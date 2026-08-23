# Official Go image with the complete toolchain pinned to 1.21.
FROM golang:1.21-alpine
ENV GOTOOLCHAIN=local
ENV CGO_ENABLED=0

WORKDIR /app

# Copy dependency metadata and warm the module cache (empty for this
# standard-library-only project, but keeps the image usable offline).
COPY go.mod go.sum ./
RUN go mod download

# Copy all project files.
COPY . .

# Precompile once so the build cache stays inside the image.
RUN go build ./...

# Container starts in a shell for inspection and manual runs.
CMD ["/bin/sh"]
