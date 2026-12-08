FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dokon-api .

FROM alpine:3.22
RUN adduser -D -H app
USER app
COPY --from=build /out/dokon-api /usr/local/bin/dokon-api
EXPOSE 9098
ENTRYPOINT ["dokon-api"]
