#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 TOSSI Foundation
# SPDX-License-Identifier: Apache-2.0

# rename-names-nf.sh <nf-dir>
#
# Renames SD-Core runtime names to TOSSI names in an NF:
#   MongoDB databases  aether, sdcore_amf, sdcore_smf -> tossi, tossi_amf, tossi_smf
#   Kafka topics       sdcore-data-source-*          -> tossi-data-source-*
#   AMF network / RAN node default name "aether"     -> "TOSSI"
#   AMF gRPC package   sdcoreAmfServer               -> tossiAmfServer (regenerated)
# Copyright lines, LICENSES/, NOTICE.txt and .github/ are left untouched.
set -euo pipefail

nf=${1:?usage: rename-names-nf.sh <nf-dir>}
cd "$nf"

files() {
	git ls-files -z -- . ':!LICENSES' ':!NOTICE.txt' ':!*.license' ':!.github' ':!go.sum' |
		xargs -0 -r grep -lIZ -E "$1" 2>/dev/null || true
}

files 'sdcore_(amf|smf)|sdcore-data-source-|sd-core-kafka-headless|SDCORE-[0-9]+' | xargs -0 -r sed -i -E \
	-e '/SPDX-FileCopyrightText/b' \
	-e 's#sdcore_amf#tossi_amf#g; s#sdcore_smf#tossi_smf#g' \
	-e 's#sdcore-data-source-#tossi-data-source-#g' \
	-e 's#"sd-core-kafka-headless"#"kafka"#g' \
	-e 's#[[:space:]]*(in next PR )?SDCORE-[0-9]+##g'

# MongoDB database name "aether" in configs
files '(MongoDBName|name):[[:space:]]*aether([[:space:]]|$)' | xargs -0 -r sed -i -E \
	-e 's#^([[:space:]]*(MongoDBName|name):[[:space:]]*)aether([[:space:]]|$)#\1tossi\3#'

# AMF default network name and RAN node name
files '(NetworkName\.Full|rANNodeName\.Value) = "aether"' | xargs -0 -r sed -i -E \
	-e 's#(NetworkName\.Full|rANNodeName\.Value) = "aether"#\1 = "TOSSI"#'

# Spell-check word lists
for w in $(git ls-files -- '*.wordlist.txt' '.wordlist.txt'); do
	sed -i -E '/^(aether|aetherproject|Aether|sdcore)$/d' "$w"
done

# BESS developer helper image
files 'registry\.aetherproject\.org/sdcore/bess_build' | xargs -0 -r sed -i \
	-e 's#registry\.aetherproject\.org/sdcore/bess_build#tossi/bess_build#g'

# AMF gRPC package (shared with sctplb): rename and regenerate
if [ -f protos/server.proto ] && grep -q 'package sdcoreAmfServer' protos/server.proto; then
	git mv protos/sdcoreAmfServer protos/tossiAmfServer
	sed -i -e 's#package sdcoreAmfServer;#package tossiAmfServer;#' \
		-e 's#go_package = "./sdcoreAmfServer"#go_package = "./tossiAmfServer"#' protos/server.proto
	files 'sdcoreAmfServer' | xargs -0 -r sed -i 's#sdcoreAmfServer#tossiAmfServer#g'
	docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOPATH=/tmp/gopath -e GOFLAGS=-buildvcs=false \
		-v "$PWD/protos:/protos" -w /protos golang:1.27.2-bookworm bash -c '
		set -e
		apt-get -o Debug::NoLocking=1 -qq update >/dev/null 2>&1 || true
		curl -sSfL -o /tmp/protoc.zip https://github.com/protocolbuffers/protobuf/releases/download/v28.2/protoc-28.2-linux-x86_64.zip
		mkdir -p /tmp/protoc && cd /tmp/protoc && python3 -c "import zipfile;zipfile.ZipFile(\"/tmp/protoc.zip\").extractall()" && chmod +x bin/protoc
		go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.1 >/dev/null 2>&1
		go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0 >/dev/null 2>&1
		cd /protos && PATH=/tmp/gopath/bin:$PATH /tmp/protoc/bin/protoc --go_out=. --go-grpc_out=. server.proto'
fi

echo "== remaining runtime names"
git grep -n -I -E 'sdcore_|sdcore-data-source|sdcoreAmfServer|"aether"|: aether$' -- . ':!.github' || echo "none"
