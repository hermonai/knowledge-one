#!/usr/bin/env bash
# Branding audit for Hermon Knowledge One.
#
# Reports every remaining occurrence of the upstream product name, classifies it,
# and fails if any unapproved occurrence survives. The point is not to reach zero
# occurrences — that would require deleting the copyright notice, the third-party
# notices and the provenance record — but to make sure every survivor is one we
# can defend.
#
# Usage: scripts/branding-audit.sh [--quiet] [--limit N]
#
# Exit 0 when every remaining occurrence is allowlisted, 1 otherwise.
#
# Written for /bin/bash 3.2 (no associative arrays, no mapfile).

set -u

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT" || exit 2

QUIET=0
LIMIT=60
while [ $# -gt 0 ]; do
  case "$1" in
    --quiet) QUIET=1 ;;
    --limit) shift; LIMIT="${1:-60}" ;;
  esac
  shift
done

# Paths whose upstream references are legally required or historically accurate.
# An entry here is a claim that the name *must* appear, not that it is
# convenient to leave it.
ALLOWED_PATHS='^(\./)?(LICENSE|THIRD_PARTY_NOTICES\.md|UPSTREAM-ATTRIBUTION\.md|LICENSE-COMPLIANCE\.md|BRANDING-AUDIT\.md|mcp-server/LICENSE|scripts/branding-audit\.sh|licenses/|third_party/)'

# Tokens that name the external hosted service rather than this product.
# Renaming them would misdescribe a third-party integration, so a line whose
# only upstream references are these is approved.
ALLOWED_TOKENS='WeKnoraCloud|weknoracloud|weKnoraCloud|weknora_cloud'

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# 1. Every occurrence, file:line:text.
grep -rniI "weknora" . \
  --exclude-dir=.git \
  --exclude-dir=node_modules \
  --exclude-dir=vendor \
  --exclude-dir=dist \
  --exclude-dir=target \
  2>/dev/null > "$WORK/all.txt" || true

# 2. Split by path allowlist.
grep -E "$ALLOWED_PATHS" "$WORK/all.txt" > "$WORK/path_allowed.txt" 2>/dev/null || true
grep -vE "$ALLOWED_PATHS" "$WORK/all.txt" > "$WORK/path_other.txt" 2>/dev/null || true

# 3. Within the remainder, approve lines whose only upstream references are
#    hosted-service identifiers. One perl process, not one per line.
perl -ne '
  my $line = $_;
  (my $copy = $line) =~ s/'"$ALLOWED_TOKENS"'//g;
  print $line if $copy =~ /weknora/i;
' "$WORK/path_other.txt" > "$WORK/unapproved.txt"

TOTAL=$(wc -l < "$WORK/all.txt" | tr -d ' ')
UNAPPROVED=$(wc -l < "$WORK/unapproved.txt" | tr -d ' ')
APPROVED=$((TOTAL - UNAPPROVED))

if [ "$QUIET" -eq 0 ]; then
  echo "branding audit"
  echo "  total occurrences : $TOTAL"
  echo "  approved          : $APPROVED  (licences, notices, provenance, hosted-service identifiers)"
  echo "  unapproved        : $UNAPPROVED"
  if [ "$UNAPPROVED" -gt 0 ]; then
    echo ""
    echo "unapproved occurrences (first $LIMIT):"
    head -n "$LIMIT" "$WORK/unapproved.txt"
    if [ "$UNAPPROVED" -gt "$LIMIT" ]; then
      echo "  ... and $((UNAPPROVED - LIMIT)) more"
    fi
  fi
fi

[ "$UNAPPROVED" -gt 0 ] && exit 1
exit 0
