package delivery //nolint:testpackage // Exercise the internal remote port without exposing remote mutation methods.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func grant() Grant {
	return Grant{Version: 1, Mission: strings.Repeat("a", 32), Revision: 1, Digest: strings.Repeat("b", 64), Repo: "owner/app", RepoID: 22, Actor: 11, Base: "main", BaseOID: strings.Repeat("c", 40), Candidate: strings.Repeat("d", 40), Checks: []Required{{"tests", 33}}}
}

type fake struct {
	g                        Grant
	head                     string
	prs                      []pull
	checks                   []run
	pushes, creates          int
	lostPush, lostPR, cancel bool
	afterCI                  func()
}

func remoteFixture() *fake {
	g := grant()
	return &fake{g: g, checks: []run{{ID: 44, Name: "tests", Head: g.Candidate, App: identity{ID: 33}, Status: "completed", Conclusion: "success", URL: "https://github.com/owner/app/runs/44"}}}
}
func (f *fake) observe() (string, error) { return f.head, nil }
func (f *fake) push() error {
	f.pushes++
	f.head = f.g.Candidate
	if f.lostPush {
		return errors.New("response lost")
	}
	return nil
}
func (f *fake) pulls() ([]pull, error) { return f.prs, nil }
func (f *fake) create() error {
	f.creates++
	repo := identity{ID: f.g.RepoID}
	f.prs = []pull{{Number: 1, State: "open", Draft: true, Body: f.g.marker(), URL: "https://github.com/owner/app/pull/1", User: identity{ID: f.g.Actor}, Base: branch{Ref: f.g.Base, SHA: f.g.BaseOID, Repo: repo}, Head: branch{Ref: f.g.branch(), SHA: f.g.Candidate, Repo: repo}}}
	if f.lostPR {
		return errors.New("creation uncertain")
	}
	return nil
}
func (f *fake) runs() ([]run, error) {
	if f.afterCI != nil {
		f.afterCI()
	}
	return f.checks, nil
}
func (f *fake) execute(dir string) (Receipt, error) {
	return reconcile(context.Background(), filepath.Join(dir, "delivery"), f.g, "proof", f, func() error {
		if f.cancel {
			return errors.New("cancelled")
		}
		return nil
	})
}

func TestRecovery(t *testing.T) {
	dir := t.TempDir()
	f := remoteFixture()
	f.lostPush = true
	f.lostPR = true
	if _, err := f.execute(dir); err == nil {
		t.Fatal("lost push")
	}
	f.head = ""
	if _, err := f.execute(dir); err == nil || f.pushes != 1 {
		t.Fatal("delayed read caused duplicate push")
	}
	f.head = f.g.Candidate
	if _, err := f.execute(dir); err == nil {
		t.Fatal("lost PR")
	}
	prs := f.prs
	f.prs = nil
	if _, err := f.execute(dir); err == nil || f.creates != 1 {
		t.Fatal("delayed read caused duplicate PR")
	}
	f.prs = prs
	for range 2 {
		r, err := f.execute(dir)
		if err != nil || r.Phase != "delivered" || r.Number != 1 || len(r.Checks) != 1 || r.ObservedAt == "" || f.pushes != 1 || f.creates != 1 {
			t.Fatalf("receipt %+v, error %v", r, err)
		}
	}
	f.g.Checks = []Required{}
	if _, err := f.execute(dir); err == nil {
		t.Fatal("grant changed")
	}
}

func TestConflicts(t *testing.T) {
	for name, mutate := range map[string]func(*fake){
		"moved ref":      func(f *fake) { f.head = f.g.BaseOID },
		"duplicate":      func(f *fake) { f.prs = append(f.prs, f.prs...) },
		"closed":         func(f *fake) { f.prs[0].State = "closed" },
		"retargeted":     func(f *fake) { f.prs[0].Base.Ref = "other" },
		"actor":          func(f *fake) { f.prs[0].User.ID++ },
		"no marker":      func(f *fake) { f.prs[0].Body = "none" },
		"foreign head":   func(f *fake) { f.prs[0].Head.Repo.ID++ },
		"wrong producer": func(f *fake) { f.checks[0].App.ID++ },
		"pending":        func(f *fake) { f.checks[0].Status = "queued" },
		"failed":         func(f *fake) { f.checks[0].Conclusion = "failure" },
		"stale":          func(f *fake) { f.checks[0].Head = f.g.BaseOID },
		"missing":        func(f *fake) { f.checks = nil },
		"ambiguous":      func(f *fake) { f.checks = append(f.checks, f.checks...) },
		"after CI":       func(f *fake) { f.afterCI = func() { f.head = "" } },
	} {
		t.Run(name, func(t *testing.T) {
			f := remoteFixture()
			if err := f.push(); err != nil {
				t.Fatal(err)
			}
			if err := f.create(); err != nil {
				t.Fatal(err)
			}
			mutate(f)
			if r, err := f.execute(t.TempDir()); err == nil || r.Phase == "delivered" || f.pushes != 1 || f.creates != 1 {
				t.Fatalf("conflict ignored %+v", r)
			}
		})
	}
}
func TestCancelAndEmptyChecks(t *testing.T) {
	f := remoteFixture()
	dir := t.TempDir()
	f.cancel = true
	if _, err := f.execute(dir); err == nil || f.pushes != 0 {
		t.Fatal("cancel ignored")
	}
	f = remoteFixture()
	f.g.Checks = []Required{}
	f.checks = nil
	dir = t.TempDir()
	if _, err := f.execute(dir); err != nil {
		t.Fatal(err)
	}
	f.cancel = true
	if r, err := f.execute(dir); err == nil || r.URL == "" {
		t.Fatal("cancelled PR invisible")
	}
}

func TestGrant(t *testing.T) {
	b, err := json.Marshal(grant())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(b); err != nil {
		t.Fatal(err)
	}
	for i, bad := range []string{
		strings.Replace(string(b), "{", `{"version":1,`, 1),
		strings.Replace(string(b), "owner/app", "../bad", 1),
		strings.Replace(string(b), "main", "a..b", 1),
		strings.Replace(string(b), "tests", "", 1),
		strings.Replace(string(b), `"checks":`, `"other":`, 1),
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if _, err := Parse([]byte(bad)); err == nil {
				t.Fatal("invalid grant")
			}
		})
	}
}

func TestStopDelivery(t *testing.T) {
	for _, phase := range []string{"pushing", "creating"} {
		t.Run(phase, func(t *testing.T) {
			dir := t.TempDir()
			f := remoteFixture()
			f.lostPush = phase == "pushing"
			f.lostPR = phase == "creating"
			if _, err := f.execute(dir); err == nil {
				t.Fatal("expected interruption")
			}
			root := filepath.Join(dir, "delivery")
			prs := f.prs
			if phase == "creating" {
				f.prs = nil
				if _, err := stopDelivery(t.Context(), root, f.g, "proof", f); err == nil {
					t.Fatal("lost draft became absent")
				}
				f.prs = prs
			}
			for range 2 {
				r, err := stopDelivery(t.Context(), root, f.g, "proof", f)
				if err != nil || r.Phase != "stopped" || f.pushes != 1 || f.creates != len(prs) {
					t.Fatal(r, err)
				}
				if len(prs) > 0 && r.URL != prs[0].URL {
					t.Fatal("URL missing")
				}
			}
			if _, err := stopDelivery(t.Context(), root, f.g, "different", f); err == nil {
				t.Fatal("changed proof accepted")
			}
		})
	}
}
