# Runtime image for one simulated LAN host in the end-to-end test. The gitport
# and seed binaries are cross-compiled on the machine running the test and
# copied in, so building this image needs no Go toolchain or module downloads.
FROM debian:trixie-slim

RUN apt-get update \
 && apt-get install -y --no-install-recommends git openssh-client ca-certificates procps \
 && rm -rf /var/lib/apt/lists/*

COPY gitport seed /usr/local/bin/

# Keep the container alive; the test drives everything through `exec`.
CMD ["sleep", "infinity"]
