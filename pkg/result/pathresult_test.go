package result

import (
	"testing"

	"github.com/get-woke/woke/pkg/rule"

	"github.com/stretchr/testify/assert"
)

func TestMatchPathRules(t *testing.T) {
	tt := []struct {
		path    string
		matches int
	}{
		{path: "/foo/bar/allowlist_test.go", matches: 1},
		{path: "/foo/allowlist/blocklist_test.go", matches: 2},
		{path: "/allow/list/.allowlist_test.go", matches: 1},
		{path: "/foo/bar/path_test.go", matches: 0},
		{path: "/foo/bar/allowlistblocklist-new.go", matches: 2},
	}
	for _, test := range tt {
		t.Run(test.path, func(t *testing.T) {
			pr := MatchPathRules(rule.DefaultRules, test.path)
			assert.Len(t, pr, test.matches)
			for _, p := range pr {
				assert.Equal(t, "Filename finding: "+p.Rule.Reason(p.LineResult.Finding), p.Reason())
			}
		})
	}
}

func TestMatchPathRulesBoundary(t *testing.T) {
	tt := []struct {
		path    string
		matches int
	}{
		{path: "/allowlist/list/test.go", matches: 1},
		{path: "/testallowlist/list/test.go", matches: 0},
		{path: "/allowtest/list/test.go", matches: 0},
		{path: "/allowlist.test/list/test.go", matches: 1},
		{path: "/allowlist.test/blocklist/test.go", matches: 2},
		{path: "/allowlisttest/blocklist/test.go", matches: 1},
		{path: "/foo/bar/path_test.go", matches: 0},
		{path: "/foo/bar/allowlistblocklist-new.go", matches: 0},
		{path: "/foo/bar/allowlist-new.go", matches: 1},
	}
	for _, test := range tt {
		t.Run(test.path, func(t *testing.T) {
			boundaryRules := make([]*rule.Rule, len(rule.DefaultRules))
			for i, defaultRule := range rule.DefaultRules {
				copyRule := *defaultRule
				copyRule.SetOptions(rule.Options{WordBoundary: true})
				boundaryRules[i] = &copyRule
			}
			pr := MatchPathRules(boundaryRules, test.path)
			assert.Len(t, pr, test.matches)
			for _, p := range pr {
				assert.Equal(t, "Filename finding: "+p.Rule.Reason(p.LineResult.Finding), p.Reason())
			}
		})
	}
}
