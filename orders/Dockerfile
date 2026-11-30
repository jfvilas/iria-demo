FROM golang:1.23-alpine AS build
ARG VERSION=dev
WORKDIR /src
COPY go.mod ./
COPY *.go ./
# -trimpath: the stack traces name the files by module path (github.com/jfvilas/iria-demo/orders/…),
# which is where they live in the repository.
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=${VERSION}" -o /orders .

FROM gcr.io/distroless/static-debian12:nonroot
ARG SOURCE
ARG REVISION
LABEL org.opencontainers.image.source=$SOURCE \
      org.opencontainers.image.revision=$REVISION \
      org.opencontainers.image.title="iria-demo orders"
COPY --from=build /orders /orders
EXPOSE 8080
ENTRYPOINT ["/orders"]
