FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false \
      -ldflags="-s -w" -o /out/atmmi-info-ui .

# distroless/static ships CA certificates (needed for the Open-Meteo and ARPA
# upstreams), a nonroot user and no shell or package manager.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/atmmi-info-ui /usr/local/bin/atmmi-info-ui

ENV PORT=3000 \
    TZ=UTC

EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD ["/usr/local/bin/atmmi-info-ui", "-healthcheck"]

ENTRYPOINT ["/usr/local/bin/atmmi-info-ui"]
