FROM golang:alpine AS build

RUN apk add git

WORKDIR /app
COPY . .

RUN go build -o /tmp/PP3S-api_handler

FROM alpine:3.19

COPY --from=build /tmp/PP3S-api_handler  /sbin/PP3S-api_handler

CMD ["/sbin/PP3S-api_handler"]
