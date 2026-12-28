FROM golang:1.25-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
WORKDIR /src/01-go/06-database/02-mysql-repository
COPY 01-go/06-database/02-mysql-repository/*.go ./

FROM source AS build
RUN CGO_ENABLED=0 go build -trimpath -o /out/task-api .

FROM alpine:3.22 AS runtime
COPY --from=build /out/task-api /usr/local/bin/task-api
USER 10001:10001
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/task-api"]
