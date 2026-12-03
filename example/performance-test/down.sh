#!/usr/bin/env bash
# Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
# SPDX-License-Identifier: Apache-2.0


set -eo pipefail
dir=$(dirname "$0")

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

    source "$dir/run_batched.sh" delete_jobs      "${namespaces[@]}"
    source "$dir/run_batched.sh" delete_services  "${namespaces[@]}"
    source "$dir/run_batched.sh" delete_clusters  "${clusters[@]}"
    source "$dir/run_batched.sh" delete_namespaces "${namespaces[@]}"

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
