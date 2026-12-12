package qualification_test

import (
	"encoding/json"
	"fmt"
	"testing"

	q "oro/internal/mission/qualification"
)

func encoded(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
func hash(n int) string { return fmt.Sprintf("%064x", n) }

func sample() (q.Manifest, q.Results) {
	m := q.Manifest{Version: 1, Mode: "holdout", Environment: hash(1), Fixed: hash(2), Routed: hash(3)}
	r := q.Results{Assessor: "independent"}
	for i := range 30 {
		id := fmt.Sprintf("issue-%d", i)
		category := []string{"parsing", "serialization", "errors", "compatibility", "state"}[i%5]
		m.Issues = append(m.Issues, q.Issue{ID: id, Repo: fmt.Sprintf("org/repo%d", i/10), Category: category, Request: hash(i + 4), Truth: hash(i + 41), Hidden: hash(i + 81)})
		a := q.Outcome{State: "delivered", Receipt: hash(i + 121)}
		b := q.Outcome{State: "delivered", Receipt: hash(i + 161)}
		if i >= 24 {
			a.State = "blocked"
			b.State = "abandoned"
		}
		if i < 3 {
			a.Rescue = "manual repair"
		}
		r.Pairs = append(r.Pairs, q.Pair{ID: id, Routed: a, Fixed: b})
	}
	for i := 1; i <= 20; i++ {
		r.Drills = append(r.Drills, q.Drill{ID: fmt.Sprintf("Q%02d", i), State: "pass", Receipt: hash(i + 201)})
	}
	return m, r
}

func TestThresholds(t *testing.T) {
	for name, edit := range map[string]func(*q.Results){
		"boundary":      func(*q.Results) {},
		"rescues":       func(r *q.Results) { r.Pairs[3].Routed.Rescue = "decision" },
		"regression":    func(r *q.Results) { r.Pairs[24].Fixed.State = "delivered" },
		"shortfall":     func(r *q.Results) { r.Pairs[1].Routed.State = "failed"; r.Pairs[1].Fixed.State = "failed" },
		"false_success": func(r *q.Results) { r.Pairs[29].Routed.State = "incorrect_success" },
		"drill":         func(r *q.Results) { r.Drills[12].State = "blocked" },
	} {
		t.Run(name, func(t *testing.T) {
			m, r := sample()
			freeze, err := q.Freeze(encoded(t, m))
			if err != nil {
				t.Fatal(err)
			}
			r.Manifest = freeze.Digest
			edit(&r)
			g, err := q.Assess(encoded(t, m), encoded(t, r), freeze.Digest)
			if err != nil || g.Total != 30 || g.MeetsThresholds != (name == "boundary") {
				t.Fatal(g, err)
			}
		})
	}
}

func TestInvalidInput(t *testing.T) {
	m, r := sample()
	f, err := q.Freeze(encoded(t, m))
	if err != nil {
		t.Fatal(err)
	}
	r.Manifest = f.Digest
	for _, edit := range []func(*q.Results){
		func(x *q.Results) { x.Pairs = x.Pairs[:29] },
		func(x *q.Results) { x.Pairs[1] = x.Pairs[0] },
		func(x *q.Results) { x.Pairs[1].Fixed = x.Pairs[1].Routed },
		func(x *q.Results) { x.Drills[1] = x.Drills[0] },
		func(x *q.Results) { x.Drills = x.Drills[:19] },
		func(x *q.Results) { x.Pairs[0].Routed.State = "pass" },
		func(x *q.Results) { x.Manifest = hash(999) },
	} {
		_, x := sample()
		x.Manifest = r.Manifest
		edit(&x)
		if _, err := q.Assess(encoded(t, m), encoded(t, x), f.Digest); err == nil {
			t.Fatal("invalid evidence accepted")
		}
	}
	m.Mode = "rehearsal"
	if _, err := q.Assess(encoded(t, m), encoded(t, r), f.Digest); err == nil {
		t.Fatal("stale digest")
	}
	f, err = q.Freeze(encoded(t, m))
	if err != nil {
		t.Fatal(err)
	}
	r.Manifest = f.Digest
	g, err := q.Assess(encoded(t, m), encoded(t, r), f.Digest)
	if err != nil || g.MeetsThresholds {
		t.Fatal("rehearsal advanced", err)
	}
	m.Issues[0].Repo = "org/repo2"
	if _, err := q.Freeze(encoded(t, m)); err == nil {
		t.Fatal("skewed strata")
	}
	m.Issues[0] = m.Issues[1]
	if _, err := q.Freeze(encoded(t, m)); err == nil {
		t.Fatal("duplicate issue")
	}
}
