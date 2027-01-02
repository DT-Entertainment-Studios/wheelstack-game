FROM --platform=$BUILDPLATFORM docker.io/madebytimo/scripts AS builder
ARG TARGETPLATFORM

WORKDIR /root/builder

ENV TARGET_PLATFORM="${TARGETPLATFORM}"

COPY Version.txt ./
COPY ./builds builds

RUN VERSION="$(cat Version.txt)" \
    && mkdir bin \
    && mv "builds/wheelstack-${VERSION}-${TARGET_PLATFORM//'/'/-}" bin/wheelstack \
    && compress.sh --decompress "builds/wheelstack-game-frontend-${VERSION}.tar.zst" \
    && ls -la \
    && mv "wheelstack-game-frontend-${VERSION}" static \
    && rm --recursive builds Version.txt

FROM scratch

COPY --from=builder /root/builder/bin /usr/bin
COPY --from=builder /root/builder/static /opt/wheelstack/static

ENV LOG_LEVEL="info"
ENV SOURCE_ADDRESS=0.0.0.0:8080
ENV STATIC_DIR="/opt/wheelstack/static"

EXPOSE 8080

CMD [ "wheelstack" ]

LABEL org.opencontainers.image.licenses="MIT"
LABEL org.opencontainers.image.source="https://github.com/DT-Entertainment-Studios/wheelstack-game"
