FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /vira .

FROM scratch
COPY --from=build /vira /vira
USER 65532:65532
ENV VIRA_ADDR=0.0.0.0:20511
EXPOSE 20511
ENTRYPOINT ["/vira"]
