FROM golang:1.27.3-bookworm AS build
WORKDIR /src
COPY go.mod *.go ./
COPY templates/ ./templates/
RUN CGO_ENABLED=0 go build -trimpath -o /out/go-requests .

FROM alpine:3.23
RUN addgroup -g 10001 app && adduser -D -H -u 10001 -G app app \
    && mkdir /data && touch /data/.keep && chown -R app:app /data
COPY --from=build /out/go-requests /usr/local/bin/go-requests
USER app
ENV APP_ADDR=0.0.0.0:8080 APP_DATA=/data/requests.json
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/go-requests"]
