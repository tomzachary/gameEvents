# syntax=docker/dockerfile:1

FROM golang:1.25 AS builder

# Set destination for COPY
WORKDIR /app

# Download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Build
RUN CGO_ENABLED=0 go build -o /build ./cmd/

FROM scratch
EXPOSE 8080

COPY --from=builder /build /main 

# Run
CMD ["/main"]