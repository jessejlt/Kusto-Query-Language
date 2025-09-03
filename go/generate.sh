#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="kqlparser"
GRAMMAR_DIR="../grammar"
TMP_DIR="_tmp_grammar"
ANTLR_VERSION="4.13.1"
JAR="antlr-${ANTLR_VERSION}-complete.jar"

if ! command -v java >/dev/null 2>&1; then
  echo "Java runtime (JRE) required for ANTLR. Please install Java 11+" >&2
  exit 1
fi

cd "$(dirname "$0")"
mkdir -p "$OUT_DIR"

if [ ! -f "$JAR" ]; then
  echo "Downloading ANTLR ${ANTLR_VERSION}..." >&2
  curl -sSLo "$JAR" "https://www.antlr.org/download/${JAR}"
fi

# Clean old generated generated files but keep manual helper parse.go if present
find "$OUT_DIR" -maxdepth 1 -type f -name '*.go' -not -name 'parse.go' -delete || true

# Prepare sanitized grammar copy (full) for Go target
rm -rf "$TMP_DIR"
mkdir -p "$TMP_DIR"
cp "$GRAMMAR_DIR"/Kql.g4 "$TMP_DIR"/Kql.g4.orig
cp "$GRAMMAR_DIR"/KqlTokens.g4 "$TMP_DIR"/KqlTokens.g4

# Apply label renames to avoid field/method conflicts in generated Go code.
# Strategy: replace exact label assignments (preceded by start, space, tab, |, (, ,) with new label prefix X)
sed -E \
  -e 's/([\t ()|,])Expression=/\1XExpr=/g' \
  -e 's/([\t ()|,])DataScopeClause=/\1XDataScope=/g' \
  -e 's/([\t ()|,])Predicate=/\1XPred=/g' \
  -e 's/([\t ()|,])Text=/\1XText=/g' \
  -e 's/([\t ()|,])Token=/\1XToken=/g' \
  -e 's/([\t ()|,])Tokens\+=/\1XTokens+=/g' \
  -e 's/([\t ()|,])Tokens=/\1XTokens=/g' \
  "$TMP_DIR"/Kql.g4.orig > "$TMP_DIR"/Kql.g4

echo "Running ANTLR generation..." >&2
pushd "$TMP_DIR" >/dev/null
java -jar "../$JAR" -Dlanguage=Go -package kqlparser -visitor -no-listener \
  -o "../$OUT_DIR" \
  Kql.g4 KqlTokens.g4
popd >/dev/null

cp "$TMP_DIR"/Kql.g4 "$OUT_DIR"/SANITIZED_Kql.g4

# go fmt
if command -v go >/dev/null 2>&1; then
  go fmt ./...
fi

echo "Generation complete. Package path: $(go list ./kqlparser 2>/dev/null || echo './kqlparser')"
