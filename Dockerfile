FROM golang:1.27-trixie AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/cdms-takehome

FROM archlinux:base
COPY --from=build /out/cdms-takehome /usr/local/bin/cdms-takehome
USER 65532:65532
ENTRYPOINT [ "/usr/local/bin/cdms-takehome" ]
