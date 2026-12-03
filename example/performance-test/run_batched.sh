#!/usr/bin/env bash
# Copyright 2026 SPDX-FileCopyrightText: Contributors to the Gardener project
# SPDX-License-Identifier: Apache-2.0

set -eo pipefail
#
# Max concurrent kubectl calls to avoid overwhelming the local machine.
PARALLEL_LIMIT=${PARALLEL_LIMIT:-20}

# Run a function in batches of PARALLEL_LIMIT to avoid spawning hundreds of
# concurrent kubectl processes which exhausts local file descriptors/PIDs.
function run_batched {
    local fn=$1
    local -a items=("${@:2}")
    local i=0 batch_pids=()
    for item in "${items[@]}"; do
        "$fn" "$item" &
        batch_pids+=($!)
        (( ++i % PARALLEL_LIMIT == 0 )) && { wait "${batch_pids[@]}"; batch_pids=(); }
    done
    wait "${batch_pids[@]}"
}

run_batched $@
