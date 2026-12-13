// Prefix aliases for configuration environment variables.
//
// The product was previously shipped under a different name, and deployments in
// the field set variables with that name's prefix. Renaming the product must
// not silently blank their configuration: an operator whose storage backend
// silently fell back to a default because `WEKNORA_...` stopped being read would
// have no error to notice, only misplaced data later.
//
// So the canonical prefix is `KNOWLEDGE_ONE_`, every historical `WEKNORA_` name
// keeps working, and the mapping is applied once at process start, before
// anything reads configuration.
package envfile

import (
	"os"
	"sort"
	"strings"
)

const (
	// CanonicalPrefix is the supported spelling for new deployments.
	CanonicalPrefix = "KNOWLEDGE_ONE_"
	// LegacyPrefix is the historical spelling, accepted for compatibility.
	LegacyPrefix = "WEKNORA_"
)

// ApplyPrefixAliases copies every canonical `KNOWLEDGE_ONE_*` variable onto its
// legacy `WEKNORA_*` equivalent and returns the canonical names it aliased.
//
// Precedence is canonical-wins. If both spellings are present and disagree, the
// canonical one takes effect, because the documented policy has to name a
// winner and "whichever the file loader happened to see last" is not one.
// Callers should log the returned names once at startup so an operator still
// using the old spelling can see that it was accepted rather than ignored.
//
// The function is idempotent: running it twice produces the same environment.
func ApplyPrefixAliases() []string {
	// Older installations may only supply the legacy spelling.
	for _, entry := range os.Environ() {
		name, value, ok := strings.Cut(entry, "=")
		if !ok || !strings.HasPrefix(name, LegacyPrefix) || name == LegacyPrefix {
			continue
		}
		key := CanonicalPrefix + strings.TrimPrefix(name, LegacyPrefix)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
	aliased := make([]string, 0, 8)
	for _, entry := range os.Environ() {
		name, value, ok := strings.Cut(entry, "=")
		if !ok || !strings.HasPrefix(name, CanonicalPrefix) {
			continue
		}
		legacy := LegacyPrefix + strings.TrimPrefix(name, CanonicalPrefix)
		if legacy == LegacyPrefix {
			continue // a bare "KNOWLEDGE_ONE_" is not a variable name
		}
		if err := os.Setenv(legacy, value); err == nil {
			aliased = append(aliased, name)
		}
	}
	sort.Strings(aliased)
	return aliased
}
