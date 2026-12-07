# Two private keys in the layers of an image that has nothing else to find: no packages, no OS, no CVE.
# The keys are made at build time, never committed: they are throwaway, and they protect nothing.
FROM docker.io/library/alpine:3.22 AS keys
RUN apk add --no-cache openssl \
    && mkdir -p /keys \
    && openssl genrsa -out /keys/id_rsa 2048 \
    && openssl ecparam -name prime256v1 -genkey -noout -out /keys/deploy-key.pem

# The pause image: it only waits, so the pod runs without a shell, a sleep or anything that listens.
FROM gcr.io/google-containers/pause:3.2@sha256:927d98197ec1141a368550822d18fa1c60bdae27b78b0c004f705f548c07814f
ARG SOURCE
ARG REVISION
LABEL org.opencontainers.image.source=$SOURCE \
      org.opencontainers.image.revision=$REVISION \
      org.opencontainers.image.title="iria-demo secrets"
COPY --from=keys /keys/ /app/config/
