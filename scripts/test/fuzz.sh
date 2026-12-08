#!/bin/sh
# Purpose: Explore every bounded parser/codec fuzz target separately from deterministic seed tests.
# Pattern: Reproducible verification entry point with caller-selected time budget.
# Usage: sh scripts/test/fuzz.sh [5s|60s]; failing inputs stay in the owning testdata/fuzz corpus.
# Related: .github/workflows/contracts.yml, docs/development.md.
set -eu
meca_fuzz_time=${1:-5s}
while read -r meca_fuzz_package meca_fuzz_target; do
    go test -tags=godbus_no_tcp "$meca_fuzz_package" -run '^$' \
        -fuzz "^${meca_fuzz_target}$" -fuzztime "$meca_fuzz_time" -timeout 3m -parallel 2
done <<'TARGETS'
./internal/agent/context/representation FuzzRepresentation
./internal/agent/context/representation FuzzJSONStrings
./internal/media/imagefile FuzzDecode
./internal/policy/command FuzzAnalyze
./internal/provider/protocol FuzzEncoderRequest
./internal/provider/protocol FuzzWireJSONEncode
./internal/provider/protocol FuzzCloudResponse
./internal/redaction FuzzIndexedStreamMask
./internal/storage/content FuzzPrefixString
./internal/storage/content FuzzRawJSONSyntax
./internal/storage/content FuzzStoredJSON
./internal/storage/content FuzzTextPrefix
./internal/tools/local/diff FuzzAnalysisCounts
./internal/tui/input FuzzBoundaryEdits
./internal/tui/markdown FuzzPlan
./internal/tui/markdown FuzzStream
TARGETS
