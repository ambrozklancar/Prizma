FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /prizma-api .

FROM alpine:3.23
RUN apk add --no-cache poppler-utils
COPY --from=build /prizma-api /prizma-api
EXPOSE 8080
ENTRYPOINT ["/prizma-api"]
