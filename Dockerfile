# Build stage — compile a static binary.
FROM golang:1.23-alpine AS build
WORKDIR /work

# No external deps (stdlib only), so just copy and build.
COPY go.mod ./
COPY levenshtein/ ./levenshtein/
COPY main.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/lev .

# Runtime stage — scratch + the static binary, non-root.
FROM alpine:3.20
RUN adduser -D -u 10001 lev
COPY --from=build /out/lev /usr/local/bin/lev
USER lev
WORKDIR /data
ENTRYPOINT ["lev"]
