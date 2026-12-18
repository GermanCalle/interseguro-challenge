FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/qr-api .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/qr-api /qr-api
COPY public /public
ENV STATIC_DIR=/public
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/qr-api"]
