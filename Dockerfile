FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/moldwright ./cmd/moldwright

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/moldwright /usr/local/bin/moldwright
USER nonroot:nonroot
EXPOSE 8773
ENTRYPOINT ["/usr/local/bin/moldwright"]
CMD ["serve", "-demo", "-addr", "0.0.0.0:8773", "-listen-any"]
