FROM golang:1.27.3-alpine AS build
WORKDIR /source
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/atm .
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/atm /app/atm
EXPOSE 5100
ENTRYPOINT ["/app/atm"]
CMD ["serve"]
