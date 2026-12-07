package rule

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultRules(t *testing.T) {
	for _, r := range DefaultRules {
		for _, term := range r.Terms {
			t.Run(r.Name+"/"+term, func(t *testing.T) {
				assert.Len(t, r.FindMatchIndexes(fmt.Sprintf("%s with other words after", term)), 1)
				assert.Len(t, r.FindMatchIndexes(fmt.Sprintf("other words before %s", term)), 1)
				assert.Len(t, r.FindMatchIndexes(fmt.Sprintf("other words %s before", term)), 1)
				assert.Len(t, r.FindMatchIndexes(term), 1)

				assert.Len(t, r.FindMatchIndexes(fmt.Sprintf("%s with other words after %s", term, term)), 2)
				assert.Len(t, r.FindMatchIndexes(fmt.Sprintf("%s other %s words before", term, term)), 2)
				assert.Len(t, r.FindMatchIndexes(fmt.Sprintf("other %s words %s before", term, term)), 2)
				assert.Len(t, r.FindMatchIndexes(fmt.Sprintf("other %s words before %s", term, term)), 2)

				if !r.Options.WordBoundary {
					assert.Len(t, r.FindMatchIndexes(fmt.Sprintf("other %s%s.", term, term)), 2)
				}
			})
		}
	}
}

func TestDefaultRulesBehavior(t *testing.T) {
	tests := []struct {
		text string
		rule string
	}{
		{"Diversity, Equity, and Inclusion", "diversity-equity-inclusion"},
		{"enableDiversityEquityInclusion", "diversity-equity-inclusion"},
		{"systemic_racism", "systemic-racism"},
		{"DEI policy", "dei-acronym"},
		{"allowlist", "allowlist"},
		{"blocklist", "blocklist"},
		{"whitelist blacklist master/slave sanity dummy", ""},
		{"deity code", ""},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			var names []string
			for _, r := range DefaultRules {
				if len(r.FindMatchIndexes(tt.text)) > 0 {
					names = append(names, r.Name)
				}
			}
			if tt.rule == "" {
				assert.Empty(t, names)
			} else {
				assert.Equal(t, []string{tt.rule}, names)
			}
		})
	}
}
