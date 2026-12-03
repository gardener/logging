#!/usr/bin/env bash
# Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
# SPDX-License-Identifier: Apache-2.0


set -eo pipefail
dir=$(dirname "$0")

namespace="fluent-bit"
nameOverride="logging"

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

function create_namespaces {
    local namespace="${1}"

    kubectl create namespace "$namespace" \
      --dry-run=client -o yaml | \
      kubectl apply -f -
}

function create_services {
    local shoot_namespace="shoot--logging--dev-${1}"
cat <<EOF | kubectl apply -f -
apiVersion: v1
kind: Service
metadata:
  name: logging
  namespace: "$shoot_namespace"
spec:
  type: ExternalName
  externalName: logging-otel-collector-shoot.fluent-bit.svc.cluster.local
EOF
}

function create_clusters {
    local cluster_name="shoot--logging--dev-${1}"
    local shoot_namespace="shoot--logging--dev-${1}"
    local shoot_name="dev-${1}"
    local project_namespace="logging"

    kubectl annotate cluster "$cluster_name" kubectl.kubernetes.io/last-applied-configuration- --ignore-not-found 2>/dev/null || true

    yq e ".metadata.name = \"$cluster_name\" | .spec.shoot.metadata.name = \"$shoot_name\" | .spec.shoot.metadata.namespace = \"$project_namespace\""  $dir/cluster/cluster.yaml | \
    kubectl apply --server-side -f -
}

function create_jobs {
    local namespace="${1}"
    kubectl delete job logger --namespace "$namespace" --ignore-not-found >/dev/null 2>&1
    cat <<EOF | kubectl apply -f -
kind: Job
apiVersion: batch/v1
metadata:
  name: logger
  namespace: "$namespace"
spec:
  parallelism: $JOBS
  completions: $JOBS
  ttlSecondsAfterFinished: 1000
  template:
    spec:
      containers:
      - name: logger
        image: nickytd/log-generator:latest
        args:
          - --wait=${LOGS_DELAY}
          - --count=${LOGS}
      restartPolicy: Never
EOF
}

kubectl wait \
  --for=jsonpath='{.status.readyReplicas}'=1 \
  --timeout=300s \
  --namespace ${namespace} \
  statefulset/${nameOverride}-victorialogs-shoot

kubectl wait \
  --for=jsonpath='{.status.readyReplicas}'=1 \
  --timeout=300s \
  --namespace ${namespace} \
  deployment/${nameOverride}-otel-collector-shoot

function create_namespaces_by_index { create_namespaces "shoot--logging--dev-${1}"; }
function create_jobs_by_index       { create_jobs "shoot--logging--dev-${1}"; }

function shoot {
    local clusters=${CLUSTERS:-10}
    local -a indices=()
    for ((i=1; i<=clusters; i++)); do indices+=("$i"); done

    run_batched create_namespaces_by_index "${indices[@]}"
    run_batched create_services "${indices[@]}"
    run_batched create_clusters "${indices[@]}"
    run_batched create_jobs_by_index "${indices[@]}"
    echo "Generated $clusters clusters"
}

function seed {
      local namespace="seed--logging--dev"
      create_namespaces "$namespace"
      create_jobs "$namespace"
      echo "Generated seed cluster"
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
