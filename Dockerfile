FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /job-finder ./cmd/job-finder

# This image has the pg_dump that fits the database.
FROM postgres:19-alpine
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /job-finder /usr/local/bin/job-finder
COPY boards.csv .
USER nobody
ENTRYPOINT ["job-finder"]
CMD ["serve"]
