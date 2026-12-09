package envfile

import (
	"os"
	"testing"
)

// TestCanonicalPrefixAliasesLegacyName is the compatibility contract: a
// deployment that renames its settings to the canonical prefix keeps working
// without also setting the historical name.
func TestCanonicalPrefixAliasesLegacyName(t *testing.T) {
	t.Setenv(CanonicalPrefix+"EXAMPLE_SETTING", "canonical-value")
	os.Unsetenv(LegacyPrefix + "EXAMPLE_SETTING")

	aliased := ApplyPrefixAliases()

	if got := os.Getenv(LegacyPrefix + "EXAMPLE_SETTING"); got != "canonical-value" {
		t.Fatalf("legacy name = %q, want canonical value", got)
	}
	found := false
	for _, name := range aliased {
		if name == CanonicalPrefix+"EXAMPLE_SETTING" {
			found = true
		}
	}
	if !found {
		t.Fatalf("aliased list %v does not report the mapped variable", aliased)
	}
}

// TestCanonicalWinsWhenBothSpellingsDisagree pins the documented precedence. A
// silent coin-flip here is how one deployment setting survives a rename and
// another quietly does not.
func TestCanonicalWinsWhenBothSpellingsDisagree(t *testing.T) {
	t.Setenv(CanonicalPrefix+"PRECEDENCE_PROBE", "canonical")
	t.Setenv(LegacyPrefix+"PRECEDENCE_PROBE", "legacy")

	ApplyPrefixAliases()

	if got := os.Getenv(LegacyPrefix + "PRECEDENCE_PROBE"); got != "canonical" {
		t.Fatalf("legacy name = %q, want canonical to win", got)
	}
}

// TestLegacyNameAloneStillWorks makes sure aliasing never blanks configuration
// that is already correct under the old spelling.
func TestLegacyNameAloneStillWorks(t *testing.T) {
	os.Unsetenv(CanonicalPrefix + "LEGACY_ONLY_PROBE")
	t.Setenv(LegacyPrefix+"LEGACY_ONLY_PROBE", "legacy-only")

	ApplyPrefixAliases()

	if got := os.Getenv(LegacyPrefix + "LEGACY_ONLY_PROBE"); got != "legacy-only" {
		t.Fatalf("legacy name = %q, want it left alone", got)
	}
	if _, present := os.LookupEnv(CanonicalPrefix + "LEGACY_ONLY_PROBE"); present {
		t.Fatal("aliasing must not invent canonical names the deployment did not set")
	}
}

// TestAliasingIsIdempotent guards the defer in Load, which can run more than
// once in tests and in embedded use.
func TestAliasingIsIdempotent(t *testing.T) {
	t.Setenv(CanonicalPrefix+"IDEMPOTENCE_PROBE", "v")

	ApplyPrefixAliases()
	ApplyPrefixAliases()

	if got := os.Getenv(LegacyPrefix + "IDEMPOTENCE_PROBE"); got != "v" {
		t.Fatalf("legacy name = %q after repeated aliasing", got)
	}
}
