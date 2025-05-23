FROM golang:alpine AS build

RUN apk add git

RUN mkdir /src
ADD . /src
WORKDIR /src

RUN go build -o /tmp/PP3S-api_handler ./main.go

FROM alpine:edge

COPY --from=build /tmp/PP3S-api_handler  /sbin/PP3S-api_handler

CMD /sbin/PP3S-api_handler
