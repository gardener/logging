#!/usr/bin/env bash
# Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
# SPDX-License-Identifier: Apache-2.0


set -eo pipefail
dir=$(dirname "$0")

PARALLEL_LIMIT=${PARALLEL_LIMIT:-20}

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


function delete_jobs {
    local namespace="${1}"
    kubectl delete jobs --all -n "$namespace" --ignore-not-found
}
function delete_services {
    local namespace="${1}"
    kubectl delete service --all -n "$namespace" --ignore-not-found
}

function delete_clusters {
    local cluster_name="${1}"
    kubectl delete cluster "$cluster_name" --ignore-not-found
}
function delete_namespaces {
    local namespace="${1}"
    kubectl delete namespace "$namespace" --ignore-not-found
}

function shoot {
    local -a namespaces=() clusters=()
    for ((i=1; i<=CLUSTERS; i++)); do
        namespaces+=("shoot--logging--dev-${i}")
        clusters+=("shoot--logging--dev-${i}")
    done

    run_batched delete_jobs      "${namespaces[@]}"
    run_batched delete_services  "${namespaces[@]}"
    run_batched delete_clusters  "${clusters[@]}"
    run_batched delete_namespaces "${namespaces[@]}"

    echo "Deleted $CLUSTERS clusters"
}

function seed {
  local namespace="seed--logging--dev"
  delete_jobs "$namespace"
  delete_namespaces "$namespace"
}

scenario="${1:-shoot}"
if [ "$scenario" == "shoot" ]; then
    shoot
elif [ "$scenario" == "seed" ]; then
    seed
else
    echo "Unknown scenario: $scenario"
    exit 1
fi
