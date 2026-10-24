#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 TOSSI Foundation
# SPDX-License-Identifier: Apache-2.0

# rebrand-nf.sh <nf-dir>
#
# Replaces Aether / SD-Core product branding in an SD-Core network function
# with TOSSI Core branding. Copyright lines (SPDX-FileCopyrightText), LICENSES/,
# NOTICE.txt, .github/ and Go module paths are left untouched.
# Prints any remaining mentions at the end for review.
set -euo pipefail

nf=${1:?usage: rebrand-nf.sh <nf-dir>}
cd "$nf"
name=$(basename "$(pwd)")
NF=$(echo "$name" | tr '[:lower:]' '[:upper:]')

# Files we may edit: tracked text files outside the excluded paths
files() {
	git ls-files -z -- . ':!LICENSES' ':!NOTICE.txt' ':!*.license' ':!.github' ':!go.mod' ':!go.sum' |
		xargs -0 -r grep -lIZ -i -E "$1" 2>/dev/null || true
}

# 1. Dockerfile OCI labels
if [ -f Dockerfile ]; then
	sed -i -E \
		-e "s#(org\.opencontainers\.image\.description=)\"Aether 5G Core ([^\"]*)\"#\1\"TOSSI Core \2\"#" \
		-e '/org\.opencontainers\.image\.authors=/d' \
		-e "s#(org\.opencontainers\.image\.vendor=)\"[^\"]*\"#\1\"TOSSI\"#" \
		-e "s#(org\.opencontainers\.image\.documentation=)\"[^\"]*\"#\1\"\$\{VCS_URL\}\"#" \
		Dockerfile
fi

# 2. Makefile image naming: tossi/<nf>
if [ -f Makefile ]; then
	sed -i -E \
		-e 's#^(DOCKER_REPOSITORY[[:space:]]*\?=).*#\1 tossi/#' \
		-e 's#^(DOCKER_IMAGE_PREFIX[[:space:]]*\?=).*#\1#' \
		Makefile
fi

# 3. Generated API headers in Go files: drop the upstream author and contact
#    lines (no TOSSI credit is added to files we did not write)
files 'Aether SD-Core team|dev@lists\.aetherproject\.org' | xargs -0 -r sed -i -E \
	-e '/^[[:space:]]*\*?[[:space:]]*Contact: dev@lists\.aetherproject\.org[[:space:]]*$/d' \
	-e '/^Authors: Aether SD-Core team$/{N;/\n$/d;s/^[^\n]*\n//}'

# 4. Test fixture hostnames
files '[a-z0-9-]+\.aether\.org' | xargs -0 -r sed -i -E \
	-e '/SPDX-FileCopyrightText/b' \
	-e 's#([a-z0-9-]+)\.aether\.org#\1.tossi.local#g'

# 5. Docs and README prose
for f in $(git ls-files -- '*.md' ':!.github' ':!LICENSES'); do
	sed -i -E \
		-e '/SPDX-FileCopyrightText/b' \
		-e '/aether5g-project\.slack\.com|docs\.sd-core\.|docs\.aetherproject\.org|aetherproject\.org\/|opennetworking\.org/d' \
		-e 's#Email us at: info@aetherproject\.org#Contact the TOSSI Core maintainers privately#' \
		-e 's#^[0-9]+\. Raise Github \[issues\]\(https://github\.com/omec-project/[^)]*\)#Raise a GitHub issue in this repository.#' \
		-e 's#Aether SD-Core#TOSSI Core#g; s#SD-Core#TOSSI Core#g; s#SD Core#TOSSI Core#g; s#sdcore#TOSSI Core#g' \
		-e 's#Aether Project#TOSSI Core#g; s#Aether#TOSSI#g' \
		"$f"
done

echo "== $NF: remaining mentions (excluding copyright, module paths, .github)"
git grep -n -I -i -E 'aether|sd-?core' -- . ':!LICENSES' ':!NOTICE.txt' ':!.github' ':!go.sum' |
	grep -v 'SPDX-FileCopyrightText' || echo "none"
