package delivery

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type github struct {
	ctx        context.Context
	grant      Grant
	token, dir string
	client     *http.Client
}

func (g *github) api(path string, data, out any) error {
	method, status := http.MethodGet, http.StatusOK
	var body bytes.Buffer
	if data != nil {
		method, status = http.MethodPost, http.StatusCreated
		if err := json.NewEncoder(&body).Encode(data); err != nil {
			return fmt.Errorf("encode draft: %w", err)
		}
	}
	if path != "/user" {
		path = "/repos/" + g.grant.Repo + path
	}
	req, err := http.NewRequestWithContext(g.ctx, method, "https://api.github.com"+path, &body)
	if err != nil {
		return fmt.Errorf("GitHub request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("GitHub %s: %w", method, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != status || strings.Contains(resp.Header.Get("Link"), `rel="next"`) {
		return fmt.Errorf("unexpected or paginated GitHub %s %s response (%d)", method, path, resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil || len(b) >= 8<<20 || bytes.Equal(bytes.TrimSpace(b), []byte("null")) || json.Unmarshal(b, out) != nil {
		return errors.New("invalid or oversized GitHub response")
	}
	return nil
}

type ref struct {
	Ref    string `json:"ref"`
	Object struct {
		SHA string `json:"sha"`
	} `json:"object"`
}

func (g *github) observe() (string, error) {
	var actor identity
	if err := g.api("/user", nil, &actor); err != nil {
		return "", err
	}
	var repo struct {
		ID      int    `json:"id"`
		Name    string `json:"full_name"`
		Private bool   `json:"private"`
	}
	if err := g.api("", nil, &repo); err != nil {
		return "", err
	}
	a := g.grant
	if actor.ID != a.Actor || repo.ID != a.RepoID || repo.Name != a.Repo || !repo.Private {
		return "", errors.New("repository or publishing actor changed")
	}
	var base ref
	if err := g.api("/git/ref/heads/"+a.Base, nil, &base); err != nil {
		return "", err
	}
	if base.Object.SHA != a.BaseOID {
		return "", errors.New("remote base moved")
	}
	var refs []ref
	if err := g.api("/git/matching-refs/heads/"+a.branch(), nil, &refs); err != nil {
		return "", err
	}
	for _, v := range refs {
		if v.Ref == "refs/heads/"+a.branch() {
			if !oid.MatchString(v.Object.SHA) {
				return "", errors.New("invalid remote head")
			}
			return v.Object.SHA, nil
		}
	}
	return "", nil
}
func (g *github) pulls() ([]pull, error) {
	owner, _, _ := strings.Cut(g.grant.Repo, "/")
	var prs []pull
	err := g.api("/pulls?state=all&per_page=100&head="+owner+":"+g.grant.branch(), nil, &prs)
	return prs, err
}
func (g *github) create() error {
	a := g.grant
	var result pull
	err := g.api("/pulls", map[string]any{
		"draft": true, "head": a.branch(), "base": a.Base,
		"title": "fix(mission): apply reviewed change " + a.Mission[:12],
		"body":  "## Verification\nOro verified the generated commit against the approved behavioral checks and recorded an independent review. Remote checks are separate.\n\n" + a.marker(),
	}, &result)
	if err != nil {
		return err
	}
	_, err = a.identify([]pull{result}, 0)
	return err
}
func (g *github) runs() ([]run, error) {
	var list struct {
		Total int   `json:"total_count"`
		Runs  []run `json:"check_runs"`
	}
	if err := g.api("/commits/"+g.grant.Candidate+"/check-runs?filter=latest&per_page=100", nil, &list); err != nil {
		return nil, err
	}
	if len(list.Runs) != list.Total {
		return nil, errors.New("incomplete GitHub check list")
	}
	return list.Runs, nil
}

// Push from a fresh bare repository so local configuration cannot redirect credentials.
func (g *github) push() error {
	dir, err := os.MkdirTemp("", "oro-publish-*")
	if err != nil {
		return fmt.Errorf("stage push: %w", err)
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(g.ctx, time.Minute)
	defer cancel()
	initCmd := exec.CommandContext(ctx, "git", "init", "--bare", "--template=", dir) //nolint:gosec // Empty private temporary directory created above.
	initCmd.Env = gitEnv()
	if err := initCmd.Run(); err != nil {
		return fmt.Errorf("initialize private push: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shallow"), []byte(g.grant.BaseOID+"\n"), 0o600); err != nil {
		return fmt.Errorf("pin push ancestry: %w", err)
	}
	target := "refs/heads/" + g.grant.branch()
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "--config-env=http.extraHeader=ORO_HEADER", "-c", "http.followRedirects=false", "push", "--no-follow-tags", "--force-with-lease="+target+":", "https://github.com/"+g.grant.Repo+".git", g.grant.Candidate+":"+target) //nolint:gosec // Only validated grant identifiers enter this fixed push.
	cmd.Env = append(gitEnv(), "GIT_OBJECT_DIRECTORY="+filepath.Join(g.dir, ".git", "objects"), "GIT_ALLOW_PROTOCOL=https", "ORO_HEADER=Authorization: Basic "+base64.StdEncoding.EncodeToString([]byte("x-access-token:"+g.token)))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("create-only push uncertain: %w", err)
	}
	return nil
}

func gitEnv() []string {
	return []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_NO_REPLACE_OBJECTS=1", "GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1"}
}
