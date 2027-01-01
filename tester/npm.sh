#!/usr/bin/env bash
set -e -o pipefail

DEPENDENCIES=(docker)
PULL_POLICY="${PULL_POLICY:-always}"
REPOSITORY_NAME="wheelstack-game"
CONTAINER_NAME="${REPOSITORY_NAME}-npm-tests-$BASHPID"
SCRIPT_DIR="$(dirname "$(realpath "$0")")"

# Help message
for ARGUMENT in "$@"; do
    if [ "$ARGUMENT" == "-h" ] || [ "$ARGUMENT" == "--help" ]; then
        echo "Usage: $(basename "$0")"
        echo "Test npm project in docker."
        exit 0
    fi
done

# Check dependencies
for CMD in "${DEPENDENCIES[@]}"; do
    if [[ -z "$(which "$CMD")" ]]; then
        echo "Error: \"${CMD}\" is missing!" >&2
        exit 10
    fi
done

function cleanup {
    docker stop "$CONTAINER_NAME" &> /dev/null || true
}
trap cleanup EXIT

PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"
mkdir --parents test-results

docker run --name "$CONTAINER_NAME" --pull "$PULL_POLICY" --rm \
    --volume "${PROJECT_DIR}:/media/workdir" \
    --workdir /media/workdir/frontend \
    docker.io/madebytimo/nodejs \
    bash -c 'set -e -o pipefail
    npm install --no-save
    ERROR_EXIT_CODE=0
    npm run test || ERROR_EXIT_CODE=$?
    npm run check
    exit "$ERROR_EXIT_CODE"
    '
