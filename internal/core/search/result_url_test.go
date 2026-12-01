package search

import "testing"

func TestResultURL(t *testing.T) {
	for _, c := range []struct {
		kind               ResultType
		indexed, mrn, want string
	}{
		{ResultTypeAsset, "/discover/runbook/marmot/[draft]-x", "mrn://asset/runbook/marmot/[draft]-x", "/discover/runbook/marmot/%5Bdraft%5D-x"},
		{ResultTypeAsset, "/discover/table/unknown/1", "", "/discover/table/unknown/1"},
		{ResultTypeGlossary, "/glossary/1", "mrn://glossary-term/marmot/x", "/glossary/1"},
	} {
		if got := ResultURL(c.kind, c.indexed, c.mrn); got != c.want {
			t.Errorf("ResultURL(%q, %q, %q) = %q, want %q", c.kind, c.indexed, c.mrn, got, c.want)
		}
	}
}
