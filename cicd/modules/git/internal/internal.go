package internal

import (
	"cicd/modules/git"
	"cicd/world"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/google/go-github/v60/github"
	"github.com/ogiusek/ioc/v2"
	"golang.org/x/oauth2"
)

type service struct {
	world.CICDWorld `inject:""`
}

func NewService(c ioc.Dic) git.Service {
	return ioc.GetServices[*service](c)
}

func (s *service) FilterRemoved(allFiles []string) []string {
	files := []string{}
	for _, file := range allFiles {
		if _, err := os.Stat(file); err == nil {
			files = append(files, file)
		}
	}
	return files
}

func (s *service) Stage(directories ...string) error {
	if len(directories) == 0 {
		return nil
	}
	args := []string{"add"}
	args = append(args, directories...)
	cmd := exec.Command("git", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s", string(output))
	}
	return nil
}

func (s *service) ghSetStatus(state git.State, desc string) error {
	token := os.Getenv("GITHUB_TOKEN")
	sha := os.Getenv("GITHUB_SHA")

	contextName := os.Getenv("CONTEXT")
	if contextName == "" {
		contextName = "github/cicd"
	}

	owner, repo, _ := strings.Cut(os.Getenv("GITHUB_REPOSITORY"), "/")
	buildURL := os.Getenv("BUILD_URL")

	if token == "" || owner == "" || repo == "" || sha == "" {
		return fmt.Errorf("missing required status environment variables")
	}

	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	status, conclusion := checkRunState(state)
	now := github.Timestamp{Time: time.Now()}

	var existingID *int64
	runs, _, err := client.Checks.ListCheckRunsForRef(ctx, owner, repo, sha, &github.ListCheckRunsOptions{
		CheckName:   github.String(contextName),
		ListOptions: github.ListOptions{PerPage: 1},
	})
	if err == nil && runs != nil && len(runs.CheckRuns) > 0 {
		existingID = runs.CheckRuns[0].ID
	}

	output := &github.CheckRunOutput{
		Title:   github.String(contextName),
		Summary: github.String(desc),
	}

	if existingID != nil {
		opts := github.UpdateCheckRunOptions{
			Name:   contextName,
			Status: github.String(status),
			Output: output,
		}
		if buildURL != "" {
			opts.DetailsURL = github.String(buildURL)
		}
		if status == "completed" {
			opts.Conclusion = github.String(conclusion)
			opts.CompletedAt = &now
		}
		_, _, err = client.Checks.UpdateCheckRun(ctx, owner, repo, *existingID, opts)
		return err
	}

	opts := github.CreateCheckRunOptions{
		Name:      contextName,
		HeadSHA:   sha,
		Status:    github.String(status),
		Output:    output,
		StartedAt: &now,
	}
	if buildURL != "" {
		opts.DetailsURL = github.String(buildURL)
	}
	if status == "completed" {
		opts.Conclusion = github.String(conclusion)
		opts.CompletedAt = &now
	}
	_, _, err = client.Checks.CreateCheckRun(ctx, owner, repo, opts)
	return err
}

func checkRunState(state git.State) (status string, conclusion string) {
	switch state {
	case git.Success:
		return "completed", "success"
	case git.Failure:
		return "completed", "failure"
	case git.Error:
		return "completed", "action_required"
	case git.Pending:
		fallthrough
	default:
		return "in_progress", ""
	}
}

func (s *service) jenkinsSetStatus(state git.State, desc string) error {
	token := os.Getenv("GITHUB_TOKEN")
	sha := os.Getenv("GITHUB_SHA")

	contextName := os.Getenv("CONTEXT")
	if contextName == "" {
		contextName = "jenkins/cicd"
	}

	owner, repo, _ := strings.Cut(os.Getenv("GITHUB_REPOSITORY"), "/")

	buildURL := os.Getenv("BUILD_URL")

	if token == "" || owner == "" || repo == "" || sha == "" {
		return fmt.Errorf("missing required status environment variables")
	}

	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	status := &github.RepoStatus{
		State:       github.String(string(state)),
		TargetURL:   github.String(buildURL),
		Description: github.String(desc),
		Context:     github.String(contextName),
	}

	_, _, err := client.Repositories.CreateStatus(ctx, owner, repo, sha, status)
	return err
}

func (s *service) SetStatus(state git.State, desc string) error {
	token := os.Getenv("SET_STATUS")
	switch token {
	case "jenkins":
		return s.jenkinsSetStatus(state, desc)
	case "github":
		fallthrough
	default:
		return s.ghSetStatus(state, desc)
	}
}
