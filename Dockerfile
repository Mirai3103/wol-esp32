FROM golang:alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /wol .

FROM alpine:3.22
COPY --from=build /wol /wol
EXPOSE 8080
ENTRYPOINT ["/wol"]
