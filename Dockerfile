FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/alertmanager-slack-threader .

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/alertmanager-slack-threader /alertmanager-slack-threader
USER nonroot:nonroot
ENTRYPOINT ["/alertmanager-slack-threader"]
