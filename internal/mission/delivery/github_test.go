package delivery //nolint:testpackage // Replace transport at the private adapter boundary.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"oro/internal/mission/app"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGitHub(t *testing.T) {
	f := remoteFixture()
	if err := f.push(); err != nil {
		t.Fatal(err)
	}
	g := github{ctx: context.Background(), grant: f.g, token: "synthetic", client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.github.com" || r.Header.Get("Authorization") != "Bearer synthetic" {
			t.Fatal("unexpected authority")
		}
		var data any
		code := 200
		path := strings.TrimPrefix(r.URL.Path, "/repos/owner/app")
		switch path {
		case "/user":
			data = identity{ID: 11}
		case "":
			data = map[string]any{"id": 22, "full_name": "owner/app", "private": true}
		case "/git/ref/heads/main":
			data = map[string]any{"object": map[string]string{"sha": f.g.BaseOID}}
		case "/git/matching-refs/heads/" + f.g.branch():
			data = []any{map[string]any{"ref": "refs/heads/" + f.g.branch(), "object": map[string]string{"sha": f.head}}}
		case "/pulls":
			if r.Method == "POST" {
				b, err := io.ReadAll(r.Body)
				if err != nil || !strings.Contains(string(b), `"draft":true`) {
					t.Fatal("must create draft")
				}
				if err := f.create(); err != nil {
					t.Fatal(err)
				}
				code = 201
				data = f.prs[0]
			} else {
				data = append([]pull{}, f.prs...)
			}
		case "/commits/" + f.head + "/check-runs":
			data = map[string]any{"total_count": 1, "check_runs": f.checks}
		default:
			t.Fatal(path)
		}
		b, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
	})}}
	r, err := reconcile(t.Context(), t.TempDir()+"/state", f.g, "proof", &g, func() error { return nil })
	if err != nil || r.Phase != "delivered" || f.creates != 1 {
		t.Fatalf("%+v %v", r, err)
	}
}
func TestRefuseMissingMission(t *testing.T) {
	if _, err := Publish(t.Context(), app.Local{Root: t.TempDir()}, grant()); err == nil {
		t.Fatal("missing mission")
	}
}
