# WhoBrokeMyAI — created by @qyyur (https://t.me/qyyur)
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -ldflags="-s -w -X github.com/iliyaghobady403-ops/whobrokemyai/internal/version.Version=1.0.0" \
    -o /out/whobrokemyai ./cmd/whobrokemyai

FROM alpine:3.20
LABEL org.opencontainers.image.title="WhoBrokeMyAI" \
      org.opencontainers.image.description="Your AI got dumber. Find out why." \
      org.opencontainers.image.source="https://github.com/iliyaghobady403-ops/whobrokemyai" \
      org.opencontainers.image.authors="@qyyur (https://t.me/qyyur)" \
      org.opencontainers.image.licenses="MIT"
RUN adduser -D -u 10001 diag
COPY --from=build /out/whobrokemyai /usr/local/bin/whobrokemyai
USER diag
WORKDIR /work
ENTRYPOINT ["whobrokemyai"]
CMD ["--help"]
