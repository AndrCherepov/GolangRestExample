FROM golang:1.25.5 AS build
WORKDIR /build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -a -o app ./cmd/server/main.go
FROM alpine:3.18
ARG BUILD_DATE_TIME
ARG BUILD_GIT_HASH
ENV BUILD_DATE_TIME=${BUILD_DATE_TIME}
ENV BUILD_GIT_HASH=${BUILD_GIT_HASH}
COPY --from=build /build/app .
CMD /app