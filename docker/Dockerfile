# GO_VERSION comes from .go-version through the Makefile.
ARG GO_VERSION
FROM golang:${GO_VERSION}-bookworm AS go
FROM node:24-bookworm-slim AS node
FROM debian:bookworm-slim

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    ca-certificates git gcc libc6-dev \
    && rm -rf /var/lib/apt/lists/*
COPY --from=go /usr/local/go /usr/local/go
# UI tests use Node's built-in test runner, without npm or a bundler.
COPY --from=node /usr/local/bin/node /usr/local/bin/node
ENV PATH="/usr/local/go/bin:${PATH}"
ARG UID=1000
ARG GID=1000
RUN if ! getent group "$GID" >/dev/null; then groupadd -g "$GID" builder; fi \
    && if ! getent passwd "$UID" >/dev/null; then useradd -m -u "$UID" -g "$GID" -s /bin/bash builder; fi
WORKDIR /src
USER ${UID}:${GID}
CMD ["bash"]
