# SPDX-FileCopyrightText: 2026 TOSSI Foundation
# SPDX-License-Identifier: Apache-2.0
#
# tossi-sriov-cni: what a DPDK UPF pod needs to attach its SR-IOV ports, built from the sources in this folder.
#   /tmp/cni/bin: sriov (the SR-IOV CNI plugin), dhcp and static (IP address plugins), vfioveth, jq
#   /usr/bin/sriovdp + /entrypoint.sh: the SR-IOV network device plugin (it tells Kubernetes the VFs a server has)
# Build from the tossi-libs root:  docker build -f cni/Dockerfile -t docker.io/adityagairola23/tossi-sriov-cni:1.0.0 cni

FROM docker.io/library/golang:1.24-alpine AS build
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
WORKDIR /src
COPY sriov-cni sriov-cni
COPY sriov-network-device-plugin sriov-network-device-plugin
COPY plugins plugins
RUN cd sriov-cni && go build -ldflags "-s -w" -o /out/sriov ./cmd/sriov
RUN cd sriov-network-device-plugin && go build -ldflags "-s -w" -o /out/sriovdp ./cmd/sriovdp
RUN cd plugins && go build -ldflags "-s -w" -o /out/dhcp ./plugins/ipam/dhcp && go build -ldflags "-s -w" -o /out/static ./plugins/ipam/static
# jq runs on the HOST (copied there with the plugins), so it must be static: the official 1.8.2 release, checksum-pinned
RUN wget -q -O /out/jq https://github.com/jqlang/jq/releases/download/jq-1.8.2/jq-linux-amd64 && \
    echo "b1c22172dd303f3be49e935aa56aa48a8b7a46e0bc838b4997d3bb451495870f  /out/jq" | sha256sum -c - && chmod +x /out/jq

FROM docker.io/library/alpine:3.22
RUN apk add --no-cache bash coreutils findutils gawk grep hwdata-pci iproute2 && \
    mkdir -p /usr/share/misc && ln -sf /usr/share/hwdata/pci.ids /usr/share/misc/pci.ids
LABEL org.opencontainers.image.title="tossi-sriov-cni" \
      org.opencontainers.image.description="SR-IOV CNI plugin and device plugin for the TossiCore DPDK user plane" \
      org.opencontainers.image.vendor="TOSSI Foundation" \
      org.opencontainers.image.licenses="Apache-2.0"
WORKDIR /tmp/cni/bin
COPY vfioveth .
COPY --from=build /out/sriov /out/dhcp /out/static /out/jq ./
COPY --from=build /out/sriovdp /usr/bin/sriovdp
COPY sriov-network-device-plugin/images/entrypoint.sh /entrypoint.sh
RUN chmod +x vfioveth /entrypoint.sh
CMD ["/entrypoint.sh"]
