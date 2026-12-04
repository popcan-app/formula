# syntax=docker/dockerfile:1
ARG GO_IMAGE=golang:1.27.2@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS build
RUN go build
FROM gcr.io/distroless/static:nonroot@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
COPY --from=build /out /app
USER 65532:65532
