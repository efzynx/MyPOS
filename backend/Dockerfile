FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY db ./db
RUN CGO_ENABLED=0 go build -o /out/mypos-api ./cmd/api && \
    CGO_ENABLED=0 go build -o /out/mypos-migrate ./cmd/migrate && \
    CGO_ENABLED=0 go build -o /out/mypos-seed ./cmd/seed

FROM alpine:3.20
RUN adduser -D mypos
USER mypos
COPY --from=build /out/mypos-api /usr/local/bin/mypos-api
COPY --from=build /out/mypos-migrate /usr/local/bin/mypos-migrate
COPY --from=build /out/mypos-seed /usr/local/bin/mypos-seed
EXPOSE 8080
ENTRYPOINT ["mypos-api"]
