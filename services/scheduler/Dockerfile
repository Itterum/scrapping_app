FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /bin/scheduler ./cmd/scheduler

FROM alpine:3.20
COPY --from=build /bin/scheduler /bin/scheduler
ENTRYPOINT ["/bin/scheduler"]
