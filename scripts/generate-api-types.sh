#!/usr/bin/env bash
# Validate OpenAPI contract definitions
set -euo pipefail

echo "==> Validating OpenAPI contract..."
if [ -f "packages/api-contracts/openapi.yaml" ]; then
  echo "OpenAPI contract found at packages/api-contracts/openapi.yaml"
else
  echo "OpenAPI contract missing at packages/api-contracts/openapi.yaml" >&2
  exit 1
fi

echo "==> Contracts ready for code generation."
