package nodes_test

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	"localai/internal/flow"
	"localai/internal/flow/nodes"
)

func TestTheMostOfAList(t *testing.T) {
	r, err := flow.NewRegistry(append(nodes.WithFiles(nil), nodes.WithPictures(nil, nil)...)...)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		kind  string
		max   int
		taken bool
	}{{"in.files", 1000, true}, {"in.files", 1001, false}, {"in.images", 200, true}, {"in.images", 201, false}} {
		_, problems := r.Check(&flow.Workflow{Format: flow.Format, Nodes: []flow.Node{{ID: "a", Type: c.kind + "@1", Params: map[string]json.RawMessage{"max": json.RawMessage(strconv.Itoa(c.max))}}}})
		refused := slices.ContainsFunc(problems, func(p flow.Problem) bool { return p.Node == "a" && p.Port == "max" })
		if refused == c.taken || c.taken && flow.Blocked(problems) {
			t.Errorf("%s %d: %+v", c.kind, c.max, problems)
		}
	}
}
