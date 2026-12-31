FROM node:26-alpine AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend .
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/dist frontend/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /job-finder .

# This image has the pg_dump that fits the database.
FROM postgres:19-alpine
RUN apk add --no-cache ca-certificates
COPY --from=build /job-finder /usr/local/bin/job-finder
USER nobody
ENTRYPOINT ["job-finder"]
CMD ["serve"]
