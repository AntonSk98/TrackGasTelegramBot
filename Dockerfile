FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go main_test.go ./
RUN go test ./... && CGO_ENABLED=0 go build -trimpath -o /bot .

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /bot /bot
USER 65532:65532
ENTRYPOINT ["/bot"]
