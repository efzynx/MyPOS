FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/mypos-api ./cmd/api

FROM alpine:3.20
RUN adduser -D mypos
USER mypos
COPY --from=build /out/mypos-api /usr/local/bin/mypos-api
EXPOSE 8080
ENTRYPOINT ["mypos-api"]
