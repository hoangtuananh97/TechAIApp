// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.

package flow

import (
	"slices"
	"testing"
)

func TestDamagedBuiltInWorkflowsAreMended(t *testing.T) {
	list := []*Workflow{graph(t, `{"id":"a","type":"x@1"}`), graph(t, `{"id":"b","type":"x@1"}`)}
	list[0].ID, list[1].ID = "one", "two"
	for name, damage := range map[string]string{
		"nothing":             `SELECT 1`,
		"another graph":       `UPDATE workflow_rev SET graph_json = '{"format":1,"nodes":[]}' WHERE workflow_id = 'one'`,
		"not JSON":            `UPDATE workflow_rev SET graph_json = '{' WHERE workflow_id = 'one'`,
		"an empty graph":      `UPDATE workflow_rev SET graph_json = '' WHERE workflow_id = 'one'`,
		"no version":          `DELETE FROM workflow_rev WHERE workflow_id = 'one'`,
		"no such version":     `UPDATE workflow SET head_rev = 9 WHERE id = 'one'`,
		"an old version":      `UPDATE workflow SET head_rev = 1 WHERE id = 'one'`,
		"another name":        `UPDATE workflow SET name = 'x' WHERE id = 'one'`,
		"no longer the app's": `UPDATE workflow SET source = 'mine' WHERE id = 'one'`,
		"no row":              `DELETE FROM workflow WHERE id = 'one'`,
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			before := *list[0]
			before.About = "an earlier edition"
			for _, l := range [][]*Workflow{{&before}, list} {
				if err := r.Provide(t.Context(), l); err != nil {
					t.Fatal(err)
				}
			}
			mine := r.add(t, `{"id":"m","type":"x@1"}`)
			if _, err := r.db.Exec(damage); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := r.Provide(t.Context(), list); err != nil {
					t.Fatal(err)
				}
			}
			w, err := r.Get(t.Context(), "one", 0)
			if err != nil || w.About != "" || len(w.Nodes) != 1 || w.Nodes[0].ID != "a" {
				t.Fatalf("%+v %v", w, err)
			}
			infos, err := r.List(t.Context())
			if err != nil || len(infos) != 3 {
				t.Fatal(infos, err)
			}
			at := func(id string) int { return slices.IndexFunc(infos, func(i Info) bool { return i.ID == id }) }
			if i := infos[at("one")]; i.Name != "Thử" || i.Source != BuiltIn || i.Rev != w.Rev || at("one") > at("two") || infos[at(mine)].Source != Mine {
				t.Errorf("%+v", infos)
			}
			if i := infos[at("one")]; i.Takes == nil || i.Gives == nil {
				t.Errorf("no lists: %+v", i)
			}
			if name == "nothing" && w.Rev != 2 {
				t.Error("a new version of what did not change", w.Rev)
			}
		})
	}
}

// Not every computer gets every workflow, and the data may come from another one.
func TestABuiltInWorkflowThatThisComputerDoesNotGet(t *testing.T) {
	r := newRig(t)
	list := []*Workflow{graph(t, listOf("x")+","+showZ, "l.l>z.v"), graph(t, listOf("y")+","+showZ, "l.l>z.v")}
	list[0].ID, list[1].ID = "one", "two"
	if err := r.Provide(t.Context(), list); err != nil {
		t.Fatal(err)
	}
	mine, err := r.Copy(t.Context(), "two", "")
	if err != nil {
		t.Fatal(err)
	}
	run := r.do(t, "two", StartOptions{}).ID
	r.Close()
	r.open(t)
	if err := r.Provide(t.Context(), list[:1]); err != nil {
		t.Fatal(err)
	}
	infos, err := r.List(t.Context())
	if err != nil || len(infos) != 2 || slices.ContainsFunc(infos, func(i Info) bool { return i.ID == "two" || i.Base != "" }) {
		t.Errorf("%+v %v", infos, err)
	}
	if v, err := r.View(t.Context(), run); err != nil || v.State != "done" {
		t.Error(v, err)
	}
	r.do(t, mine.ID, StartOptions{})
	if err := r.Provide(t.Context(), list); err != nil { // and back again
		t.Fatal(err)
	}
	if infos, err = r.List(t.Context()); err != nil || len(infos) != 3 {
		t.Errorf("%+v %v", infos, err)
	}
}
