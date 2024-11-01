FROM --platform=$BUILDPLATFORM golang:1.23 AS builder

ARG GIT_TOKEN
RUN git config --global url."https://oauth2:${GIT_TOKEN}@gitlab.com".insteadOf "https://gitlab.com" \
    && go env -w GOPRIVATE=gitlab.com/tienlb/*

WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg \
    go mod download
COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg \
    GOPROXY=https://goproxy.cn GOOS="$TARGETOS" GOARCH="$TARGETARCH" make build

FROM debian:stable-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
		ca-certificates  \
        netbase \
        && rm -rf /var/lib/apt/lists/ \
        && apt-get autoremove -y && apt-get autoclean -y && apt-get clean

COPY --from=builder /src/bin /app

WORKDIR /app

EXPOSE 8299
EXPOSE 9299
VOLUME /data/conf

CMD ["./main", "-conf", "/data/conf"]
