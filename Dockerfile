FROM golang:1.25-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY cmd cmd
COPY internal internal

RUN go build -ldflags="-s -w" -o /out/publish ./cmd/publish

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/publish /usr/local/bin/publish
ENTRYPOINT ["/usr/local/bin/publish"]
