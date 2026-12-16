#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Pulls a digest-pinned Docker Official Image on GitHub Actions runners and prints
# the reference to run it by. Docker Hub sometimes turns the hosted runners away
# ("toomanyrequests", or it rejects the login their image carries); Amazon's and
# Google's public mirrors of the official images then serve the same digest.
# Docker knows an image pulled from a mirror only by the mirror's name, so
# callers run the printed reference.

set -euo pipefail

RETRY_DELAY="${MICDROP_DOCKER_PULL_RETRY_DELAY_SECONDS:-5}"

if [ "$#" -ne 1 ]; then
  echo "Usage: $0 <name>[:<tag>]@sha256:<digest>" >&2
  exit 2
fi
image="$1"
if [[ ! "$image" =~ ^[a-z0-9][a-z0-9._-]*(:[A-Za-z0-9_][A-Za-z0-9._-]*)?@sha256:[0-9a-f]{64}$ ]]; then
  echo "$image is not a Docker Official Image pinned by digest" >&2
  exit 2
fi
name="${image%%[:@]*}"
digest="${image##*@}"

candidates=(
  "$image"
  "public.ecr.aws/docker/library/$name@$digest"
  "mirror.gcr.io/library/$name@$digest"
)

for attempt in 1 2 3; do
  for candidate in "${candidates[@]}"; do
    # Only the chosen reference goes to stdout.
    if docker pull "$candidate" >&2; then
      printf '%s\n' "$candidate"
      exit 0
    fi
    echo "Could not pull $candidate" >&2
  done
  if [ "$attempt" -eq 3 ]; then
    echo "No registry delivered $image in ${attempt} rounds" >&2
    exit 1
  fi
  echo "Pull round ${attempt}/3 failed; retrying in ${RETRY_DELAY}s..." >&2
  sleep "$RETRY_DELAY"
done
