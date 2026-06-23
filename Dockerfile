# Build the buktio operator (separate module).
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/buktio-operator .

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=build /out/buktio-operator /buktio-operator
USER 65532:65532
ENTRYPOINT ["/buktio-operator"]
