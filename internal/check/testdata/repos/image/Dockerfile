ARG BASE=docker.io/redroid/redroid:16.0.0_64only-latest@sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc
FROM debian:trixie-slim@sha256:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd AS prune
COPY --from=base / /rootfs
FROM ${BASE} AS base
FROM scratch
COPY --from=prune /rootfs /
