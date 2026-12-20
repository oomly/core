FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg

ARG COMMIT=unknown
ARG BRANCH=unknown
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags "-X oomly/internal/version.Commit=${COMMIT} -X oomly/internal/version.Branch=${BRANCH}" \
    -o /out/api ./cmd/api

FROM alpine:3.22
WORKDIR /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/api ./api
COPY config/dev.yaml ./config/dev.yaml

USER 65532:65532
ENTRYPOINT ["/app/api"]
