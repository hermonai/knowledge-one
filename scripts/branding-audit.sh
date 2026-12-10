#!/usr/bin/env bash
# Branding audit for Hermon Knowledge One.
#
# Reports every remaining occurrence of the upstream product name, classifies it
# into the categories defined in docs/parity/REBRAND-MANIFEST.md, and fails if any
# Category A (display text) survivor remains.
#
# The point is not to reach zero occurrences — that would require deleting the
# copyright notice, the third-party notices and the provenance record — but to
# make sure every survivor is one we can defend, and to keep the number that
# fails the build narrow enough to act on.
#
# Usage: scripts/branding-audit.sh [--quiet] [--limit N] [--all]
#
#   --all   print every Category A survivor, not just the first N.
#
# Exit 0 when there are no Category A survivors, 1 otherwise.
#
# Written for /bin/bash 3.2 (no associative arrays, no mapfile).

set -u

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT" || exit 2

QUIET=0
LIMIT=40
while [ $# -gt 0 ]; do
  case "$1" in
    --quiet) QUIET=1 ;;
    --all) LIMIT=100000 ;;
    --limit) shift; LIMIT="${1:-40}" ;;
  esac
  shift
done

# Paths whose upstream references are legally required or historically accurate.
# An entry here is a claim that the name *must* appear, not that it is
# convenient to leave it.
ALLOWED_PATHS='^(\./)?(LICENSE|THIRD_PARTY_NOTICES\.md|UPSTREAM-ATTRIBUTION\.md|LICENSE-COMPLIANCE\.md|BRANDING-AUDIT\.md|mcp-server/LICENSE|scripts/branding-audit\.sh|licenses/|third_party/)'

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

grep -E "$ALLOWED_PATHS" "$WORK/all.txt" > "$WORK/cat_d.txt" 2>/dev/null || true
grep -vE "$ALLOWED_PATHS" "$WORK/all.txt" > "$WORK/other.txt" 2>/dev/null || true

# 2. Classify the remainder by token shape. Each pattern below is a claim that
#    the occurrence is not display text, and the reason is named beside it.
#
#    C — the hosted service. Renaming it would misdescribe a third party.
#    B — compatibility-sensitive keys. Renaming without a migration logs users
#        out or drops their saved selection.
#    E — identifiers and provenance: symbols, paths, env vars, headers, user
#        agents, asset names and upstream URLs.
#
#    Whatever survives all of them is A: a bare word in prose or a string, which
#    is what this audit exists to fail on.
perl -ne '
  my $line = $_;

  # C first: if removing the hosted-service tokens removes every occurrence,
  # the line names that service and nothing else.
  my $after_c = $line;
  $after_c =~ s/WeKnoraCloud|weknoracloud|weKnoraCloud|weknora_cloud//g;
  if ($after_c !~ /weknora/i) { print "C\t$line"; next; }

  my $after_b = $after_c;
  $after_b =~ s/weknora_token|weknora_refresh_token|weknora_selected_tenant_id//g;
  $after_b =~ s/WeKnora_settings|WeKnora_theme|weknora_lite_mode//g;
  if ($after_b !~ /weknora/i) { print "B\t$line"; next; }

  my $after_e = $after_b;
  $after_e =~ s{Tencent/WeKnora}{}g;
  $after_e =~ s{X-WeKnora-[A-Za-z-]+}{}g;
  $after_e =~ s{WEKNORA_[A-Za-z_]+}{}g;
  $after_e =~ s{WeKnora-[A-Za-z]+}{}g;
  $after_e =~ s{WeKnora[A-Za-z0-9_]+}{}g;
  $after_e =~ s{weknora[A-Za-z0-9_]+}{}g;
  $after_e =~ s{weknora[-.][A-Za-z0-9.-]+}{}g;
  if ($after_e !~ /weknora/i) { print "E\t$line"; next; }

  print "A\t$line";
' "$WORK/other.txt" > "$WORK/classified.txt"

count() { grep -c "^$1	" "$WORK/classified.txt" 2>/dev/null || true; }
C_A=$(count A); C_B=$(count B); C_C=$(count C); C_E=$(count E)
C_D=$(wc -l < "$WORK/cat_d.txt" | tr -d ' ')
TOTAL=$(wc -l < "$WORK/all.txt" | tr -d ' ')

grep "^A	" "$WORK/classified.txt" | cut -f2- > "$WORK/cat_a.txt" || true

if [ "$QUIET" -eq 0 ]; then
  echo "branding audit"
  echo "  total occurrences : $TOTAL"
  echo "  A  display text   : $C_A   <- must reach zero"
  echo "  B  storage keys   : $C_B   (need a migration before renaming)"
  echo "  C  hosted service : $C_C   (third party; renaming would misdescribe it)"
  echo "  D  legal/provenance: $C_D"
  echo "  E  identifiers    : $C_E   (symbols, paths, env vars, headers, URLs)"
  if [ "$C_A" -gt 0 ]; then
    echo ""
    echo "Category A survivors (first $LIMIT):"
    head -n "$LIMIT" "$WORK/cat_a.txt"
    if [ "$C_A" -gt "$LIMIT" ]; then
      echo "  ... and $((C_A - LIMIT)) more"
    fi
  fi
fi

[ "$C_A" -gt 0 ] && exit 1
exit 0
