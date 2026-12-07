<!-- SPDX-FileCopyrightText: 2026 TOSSI Foundation -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

<p align="center">
  <img src="docs/images/tossi_logo.webp" width="96" alt="TOSSI logo">
</p>

<h1 align="center">TOSSI Core Libraries</h1>

<p align="center">
  The shared Go libraries of TOSSI Core: 3GPP SBI models and clients, NAS, NGAP and common helpers, in one Go module.
</p>

<p align="center">
  <a href="https://github.com/TOSSI-Foundation/TOSSI-CORE"><b>TOSSI Core</b></a>
  &nbsp;·&nbsp;
  <a href="https://tossi.org/docs/">Documentation</a>
  &nbsp;·&nbsp;
  <a href="#build-and-test">Build and test</a>
</p>

## Overview

The TOSSI Core network functions written in Go import their 3GPP models, protocol codecs and common helpers from this
module, so every network function uses the same version of each. The module was made from four Aether SD-Core
(omec-project) libraries, imported unmodified and then joined into one Go module. Parts of these libraries were first
developed by free5GC.

| Item | Value |
|---|---|
| Go module | `github.com/TOSSI-Foundation/Tossi-libs` |
| Version | 1.0.0-dev (file `VERSION`) |
| Used by | tossi-amf, tossi-ausf, tossi-lmf, tossi-mcx, tossi-nef, tossi-nrf, tossi-nssf, tossi-nwdaf, tossi-pcf, tossi-senf, tossi-smf, tossi-udm, tossi-udr, tossi-upf, tossi-eupf |
| Licence | Apache-2.0 |

## Packages

| Package | Content | From |
|---|---|---|
| `openapi` | 3GPP SBI models and clients (Namf, Nausf, Nlmf, Nnrf, Nnssf, Nnwdaf, Npcf, Nsmf, Nudm, Nudr), NRF cache, NF configuration API | omec-project/openapi v2.2.5 |
| `nas` | NAS message encoding and decoding, NAS security | omec-project/nas v2.2.5 |
| `ngap` | NGAP encoding and decoding (APER) | omec-project/ngap v2.1.7 |
| `util` | Logger, MongoDB access, HTTP/2, Milenage, UE authentication, FSM, ID generator, DRSM | omec-project/util v1.9.2 |
| `cni` | SR-IOV and IP address plugins for the DPDK user plane (separate Go modules) | see below |

nas v2.2.5 and ngap v2.1.7 are used because later tags removed the OpenAPI conversion helpers that the released AMF
and SMF still call. [UPSTREAM.md](UPSTREAM.md) gives the exact tags and commits.

## What TOSSI adds

These changes are TOSSI work on top of the imported libraries. The full record is in the git history.

| Change | Description |
|---|---|
| One Go module | The four libraries are one module with one `go.mod`. |
| TOSSI Core log format | `util/logger`: one line format for all network functions (time, NF, category, level, message, `key=value` fields), a ready line, and a periodic status line (`TOSSI_STATUS_INTERVAL`). |
| SenF support | NF type SenF, service `nsenf-sensing` and `SenfInfo` in the NF profile (TS 29.510), kept in discovery results and in BSON. |
| gNB ID conversion | `ngap/ngapConvert/gnbid.go`: NGAP gNB ID to and from the TS 29.571 `gNBValue` hex form. |
| Error text | Problem details with `*string` title and detail are written as text. |
| `cni/` | SR-IOV CNI, SR-IOV network device plugin, CNI IP address plugins and the `vfioveth` helper, built into one image with `cni/Dockerfile` (with a static, checksum-pinned `jq`) for the UPF chart. |
| Rebranding | Upstream branding removed from headers and documentation; TOSSI Core names used. |

## Use from a network function

```go
import (
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/Tossi-libs/nas/nasMessage"
	"github.com/TOSSI-Foundation/Tossi-libs/ngap/ngapType"
	"github.com/TOSSI-Foundation/Tossi-libs/util/logger"
)
```

The TOSSI Core network functions use this repository from a sibling folder, with this line in their `go.mod`:

```text
replace github.com/TOSSI-Foundation/Tossi-libs => ../tossi-libs
```

Their Dockerfiles take it as a second build context: `docker build --build-context tossilibs=../tossi-libs ...`.

## Build and test

```sh
go build ./... && go vet ./... && go test ./...
```

The CNI image:

```sh
docker build -f cni/Dockerfile -t <tag> cni
```

## Project layout

```text
openapi/   3GPP SBI models and clients
nas/       NAS codec and security
ngap/      NGAP codec (APER)
util/      logger, MongoDB, HTTP/2, Milenage, UE auth, FSM, ID generator, DRSM
cni/       SR-IOV CNI, device plugin, IP address plugins and vfioveth (own Go modules)
LICENSES/  licence texts
```

Each of `openapi/`, `nas/`, `ngap/` and `util/` keeps its original `LICENSES/` folder, and `nas/`, `ngap/` and `util/`
keep their `NOTICE.txt`.

## License

Licensed under the Apache License, Version 2.0 (see [LICENSE](LICENSE)). This repository contains code from the
projects listed in References; their copyright notices are kept in the source files and in [NOTICE.txt](NOTICE.txt).
The test data file `cni/sriov-network-device-plugin/pkg/utils/testdata/pci.ids` is GPL-2.0-or-later OR BSD-3-Clause
and is not shipped.

## References

| Project | Use in this repository | Licence |
|---|---|---|
| [omec-project/openapi](https://github.com/omec-project/openapi) | `openapi/` (v2.2.5) | Apache-2.0 |
| [omec-project/nas](https://github.com/omec-project/nas) | `nas/` (v2.2.5) | Apache-2.0 |
| [omec-project/ngap](https://github.com/omec-project/ngap) | `ngap/` (v2.1.7) | Apache-2.0 |
| [omec-project/util](https://github.com/omec-project/util) | `util/` (v1.9.2) | Apache-2.0 |
| [free5GC](https://www.free5gc.org/) | Origin of parts of the SD-Core libraries | Apache-2.0 |
| [CNI plugins](https://github.com/containernetworking/plugins) | `cni/plugins/` (1.9.1: ipam/dhcp, ipam/static, pkg) | Apache-2.0 |
| [SR-IOV CNI](https://github.com/k8snetworkplumbingwg/sriov-cni) | `cni/sriov-cni/` (2.10.0) | Apache-2.0 |
| [SR-IOV Network Device Plugin](https://github.com/k8snetworkplumbingwg/sriov-network-device-plugin) | `cni/sriov-network-device-plugin/` (3.11.0) | Apache-2.0 |
| vfioveth (Open Networking Foundation) | `cni/vfioveth` | Apache-2.0 |
| [Gin](https://github.com/gin-gonic/gin) | Gin logging in `util/logger` | MIT |
| [MongoDB Go Driver](https://go.mongodb.org/mongo-driver) | `util/mongoapi` | Apache-2.0 |
| [zap](https://go.uber.org/zap) | `util/logger` | MIT |
| [json-patch](https://github.com/evanphx/json-patch) | JSON Patch in `util/mongoapi` | BSD-3-Clause |
| [oauth2](https://golang.org/x/oauth2) | OAuth2 in the `openapi` clients | BSD-3-Clause |
| 3GPP TS 23.003 | Numbering, addressing and identification | Specification |
| 3GPP TS 23.501 | System architecture for the 5G System | Specification |
| 3GPP TS 24.501 | Non-Access-Stratum (NAS) protocol for 5GS | Specification |
| 3GPP TS 29.500 | Technical Realization of Service Based Architecture | Specification |
| 3GPP TS 29.510 | Network Function Repository Services | Specification |
| 3GPP TS 29.571 | Common Data Types for Service Based Interfaces | Specification |
| 3GPP TS 33.501 | Security architecture and procedures for 5G System | Specification |
| 3GPP TS 38.413 | NG Application Protocol (NGAP) | Specification |
