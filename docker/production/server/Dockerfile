# Build with GoReleaser
# cf.) https://goreleaser.com/customization/dockers_v2/

FROM gcr.io/distroless/base-debian13:nonroot

ARG TARGETPLATFORM

COPY --chown=nonroot:nonroot $TARGETPLATFORM/agricoladb-server /agricoladb-server
COPY --chown=nonroot:nonroot agricoladb.sqlite /agricoladb.sqlite

ENV PORT=8000
EXPOSE $PORT

ENV DB_PATH=/agricoladb.sqlite

ENTRYPOINT ["/agricoladb-server"]
