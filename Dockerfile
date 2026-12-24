# SPDX-License-Identifier: AGPL-3.0-only
FROM scratch
ARG TARGETARCH=amd64
COPY dist/stations/GRGPU-Station-linux-${TARGETARCH} /station
USER 65532:65532
ENTRYPOINT ["/station","-dir","/data"]
CMD ["-help"]
