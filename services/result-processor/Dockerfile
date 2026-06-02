FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /bin/result-processor ./cmd/result-processor

FROM alpine:3.20
COPY --from=build /bin/result-processor /bin/result-processor
ENTRYPOINT ["/bin/result-processor"]
