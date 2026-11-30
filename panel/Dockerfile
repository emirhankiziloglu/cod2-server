# syntax=docker/dockerfile:1.7
# CoD2 web panel: single static Go binary + embedded UI.
FROM --platform=linux/amd64 golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
COPY web ./web
COPY fx ./fx
RUN go vet ./... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/cod2panel .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/cod2panel /cod2panel
# Same uid as the game server so both can write the shared /config volume.
USER 1000:1000
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 CMD ["/cod2panel", "-healthcheck"]
ENTRYPOINT ["/cod2panel"]
