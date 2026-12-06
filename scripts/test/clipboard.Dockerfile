# Purpose: Supply an isolated Linux X11 display for clipboard and WSL-fixture verification.
# Pattern: Disposable development-only image with a pinned operating-system base.
# Usage: The Linux integration profile builds and removes a unique image from this file.
# Related: scripts/test/integration_linux.py, scripts/test/clipboard-display.sh.
FROM ubuntu@sha256:73b999393d07f2bf65a40373778a44dc9a6d54ad7718d29247d8ff9413c4d6a8
RUN apt-get update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends xvfb xclip x11-utils \
    && rm -rf /var/lib/apt/lists/*
