# Base images are pinned by digest (multi-arch index) for reproducible builds. To update, bump the
# tag and replace the digest with the one `docker pull <image:tag>` prints. The exact Go tag
# matters: the image sets GOTOOLCHAIN=local, so go.mod's toolchain line is not enforced here.
FROM golang:1.27.3-alpine@sha256:fa3d596898d9f126af7c01d14ee7597bab3f39cccf392ef36b69fe77cd681f18 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false \
      -ldflags="-s -w" -o /out/atmmi-info-ui .

# distroless/static ships CA certificates (needed to verify every upstream: ATM,
# giromilano, Open-Meteo, ARPA), a nonroot user and no shell or package manager.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:25ac8f0c3b2334a9eb05452266bd4697864a8c8ef0ef71e5e6480d7f92868329
COPY --from=build /out/atmmi-info-ui /usr/local/bin/atmmi-info-ui

ENV PORT=3000 \
    TZ=UTC

EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD ["/usr/local/bin/atmmi-info-ui", "-healthcheck"]

ENTRYPOINT ["/usr/local/bin/atmmi-info-ui"]
