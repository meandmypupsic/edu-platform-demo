package main

import (
	"bufio"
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
	"strconv"
	"strings"
	"time"
)

const (
	defaultOwner = "meandmypupsic"
	defaultRepo  = "edu-platform-demo"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		req, err := readRequest(reader)
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			writeLog("read error: " + err.Error())
			return
		}

		if strings.HasPrefix(req.Method, "notifications/") {
			continue
		}

		result, rpcErr := handleRequest(req)
		resp := rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: result, Error: rpcErr}
		if err := writeResponse(resp); err != nil {
			writeLog("write error: " + err.Error())
			return
		}
	}
}

func readRequest(reader *bufio.Reader) (rpcRequest, error) {
	var contentLength int

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return rpcRequest{}, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
			value = strings.TrimSpace(strings.TrimPrefix(value, "content-length:"))
			n, err := strconv.Atoi(value)
			if err != nil {
				return rpcRequest{}, err
			}
			contentLength = n
		}
	}

	if contentLength == 0 {
		return rpcRequest{}, fmt.Errorf("missing Content-Length")
	}

	body := make([]byte, contentLength)
	if _, err := io.ReadFull(reader, body); err != nil {
		return rpcRequest{}, err
	}

	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return rpcRequest{}, err
	}
	return req, nil
}

func writeResponse(resp rpcResponse) error {
	body, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

func writeLog(message string) {
	fmt.Fprintln(os.Stderr, "github-mcp: "+message)
}

func handleRequest(req rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		return map[string]any{
			"protocolVersion": "2024-11-05",
			"serverInfo": map[string]any{
				"name":    "github-demo-tools",
				"version": "0.1.0",
			},
			"capabilities": map[string]any{
				"tools": map[string]any{},
			},
		}, nil
	case "tools/list":
		return map[string]any{"tools": tools()}, nil
	case "tools/call":
		var params toolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil, &rpcError{Code: -32602, Message: err.Error()}
		}
		return callTool(params), nil
	case "ping":
		return map[string]any{}, nil
	default:
		return nil, &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}
}

func tools() []map[string]any {
	return []map[string]any{
		{
			"name":        "github_create_repo",
			"description": "Create a GitHub repository and configure local origin for this demo workspace.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Repository name.",
						"default":     defaultRepo,
					},
					"private": map[string]any{
						"type":        "boolean",
						"description": "Create private repository.",
						"default":     true,
					},
					"description": map[string]any{
						"type":        "string",
						"description": "Repository description.",
					},
					"defaultBranch": map[string]any{
						"type":        "string",
						"description": "Local default branch to use before first push.",
						"default":     "master",
					},
				},
			},
		},
		{
			"name":        "github_commit_all",
			"description": "Stage all local changes and create a git commit.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"message": map[string]any{
						"type":        "string",
						"description": "Commit message.",
					},
				},
				"required": []string{"message"},
			},
		},
		{
			"name":        "github_push_branch",
			"description": "Push a local branch to GitHub using GITHUB_TOKEN without storing the token in git remote.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo": map[string]any{
						"type":        "string",
						"description": "Repository name.",
						"default":     defaultRepo,
					},
					"branch": map[string]any{
						"type":        "string",
						"description": "Local branch to push. Defaults to current branch.",
					},
					"force": map[string]any{
						"type":        "boolean",
						"description": "Force push with lease.",
						"default":     false,
					},
				},
			},
		},
		{
			"name":        "github_create_pull_request",
			"description": "Create a GitHub pull request from a branch into master.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo": map[string]any{
						"type":        "string",
						"description": "Repository name.",
						"default":     defaultRepo,
					},
					"head": map[string]any{
						"type":        "string",
						"description": "Source branch.",
					},
					"base": map[string]any{
						"type":        "string",
						"description": "Target branch.",
						"default":     "master",
					},
					"title": map[string]any{
						"type":        "string",
						"description": "Pull request title.",
					},
					"body": map[string]any{
						"type":        "string",
						"description": "Pull request body.",
					},
				},
				"required": []string{"head", "title"},
			},
		},
	}
}

func callTool(params toolCallParams) toolResult {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var text string
	var err error

	switch params.Name {
	case "github_create_repo":
		text, err = githubCreateRepo(ctx, params.Arguments)
	case "github_commit_all":
		text, err = githubCommitAll(ctx, params.Arguments)
	case "github_push_branch":
		text, err = githubPushBranch(ctx, params.Arguments)
	case "github_create_pull_request":
		text, err = githubCreatePullRequest(ctx, params.Arguments)
	default:
		err = fmt.Errorf("unknown tool: %s", params.Name)
	}

	if err != nil {
		return toolResult{
			Content: []toolContent{{Type: "text", Text: err.Error()}},
			IsError: true,
		}
	}
	return toolResult{Content: []toolContent{{Type: "text", Text: text}}}
}

func githubCreateRepo(ctx context.Context, raw json.RawMessage) (string, error) {
	var args struct {
		Name          string `json:"name"`
		Private       *bool  `json:"private"`
		Description   string `json:"description"`
		DefaultBranch string `json:"defaultBranch"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if args.Name == "" {
		args.Name = defaultRepo
	}
	private := true
	if args.Private != nil {
		private = *args.Private
	}
	if args.Description == "" {
		args.Description = "Demo project for AI agent code review and fix workflow"
	}
	if args.DefaultBranch == "" {
		args.DefaultBranch = "master"
	}

	token, err := githubToken()
	if err != nil {
		return "", err
	}
	owner := githubOwner()

	payload := map[string]any{
		"name":        args.Name,
		"private":     private,
		"description": args.Description,
		"auto_init":   false,
	}
	var out struct {
		HTMLURL  string `json:"html_url"`
		CloneURL string `json:"clone_url"`
	}
	status, body, err := githubJSON(ctx, http.MethodPost, "https://api.github.com/user/repos", token, payload, &out)
	if err != nil {
		return "", err
	}
	if status == http.StatusUnprocessableEntity && strings.Contains(string(body), "name already exists") {
		status, body, err = githubJSON(ctx, http.MethodGet, fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, args.Name), token, nil, &out)
		if err != nil {
			return "", err
		}
	}
	if status < 200 || status > 299 {
		return "", fmt.Errorf("github api returned %d: %s", status, strings.TrimSpace(string(body)))
	}

	workspace, err := workspaceDir()
	if err != nil {
		return "", err
	}
	currentBranch, _ := git(ctx, workspace, "branch", "--show-current")
	currentBranch = strings.TrimSpace(currentBranch)
	if currentBranch != "" && currentBranch != args.DefaultBranch {
		if _, err := git(ctx, workspace, "branch", "-M", args.DefaultBranch); err != nil {
			return "", err
		}
	}

	remoteURL := fmt.Sprintf("https://github.com/%s/%s.git", owner, args.Name)
	if _, err := git(ctx, workspace, "remote", "get-url", "origin"); err != nil {
		if _, err := git(ctx, workspace, "remote", "add", "origin", remoteURL); err != nil {
			return "", err
		}
	} else {
		if _, err := git(ctx, workspace, "remote", "set-url", "origin", remoteURL); err != nil {
			return "", err
		}
	}

	return fmt.Sprintf("Repository is ready: %s\nLocal origin: %s\nLocal default branch: %s", out.HTMLURL, remoteURL, args.DefaultBranch), nil
}

func githubCommitAll(ctx context.Context, raw json.RawMessage) (string, error) {
	var args struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Message) == "" {
		return "", fmt.Errorf("message is required")
	}

	workspace, err := workspaceDir()
	if err != nil {
		return "", err
	}
	if _, err := git(ctx, workspace, "add", "."); err != nil {
		return "", err
	}
	status, err := git(ctx, workspace, "status", "--short")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(status) == "" {
		return "No local changes to commit.", nil
	}
	out, err := git(ctx, workspace, "commit", "-m", args.Message)
	if err != nil {
		return "", err
	}
	return out, nil
}

func githubPushBranch(ctx context.Context, raw json.RawMessage) (string, error) {
	var args struct {
		Repo   string `json:"repo"`
		Branch string `json:"branch"`
		Force  bool   `json:"force"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if args.Repo == "" {
		args.Repo = defaultRepo
	}
	workspace, err := workspaceDir()
	if err != nil {
		return "", err
	}
	if args.Branch == "" {
		out, err := git(ctx, workspace, "branch", "--show-current")
		if err != nil {
			return "", err
		}
		args.Branch = strings.TrimSpace(out)
	}
	if args.Branch == "" {
		return "", fmt.Errorf("branch is required")
	}
	token, err := githubToken()
	if err != nil {
		return "", err
	}
	remoteURL := fmt.Sprintf("https://github.com/%s/%s.git", githubOwner(), args.Repo)
	authHeader := githubGitAuthHeader(token)

	pushArgs := []string{
		"-c", "http.extraHeader=" + authHeader,
		"push", "-u", remoteURL,
		args.Branch + ":" + args.Branch,
	}
	if args.Force {
		pushArgs = append(pushArgs[:4], append([]string{"--force-with-lease"}, pushArgs[4:]...)...)
	}
	out, err := git(ctx, workspace, pushArgs...)
	if err != nil {
		return "", err
	}
	return out, nil
}

func githubCreatePullRequest(ctx context.Context, raw json.RawMessage) (string, error) {
	var args struct {
		Repo  string `json:"repo"`
		Head  string `json:"head"`
		Base  string `json:"base"`
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if args.Repo == "" {
		args.Repo = defaultRepo
	}
	if args.Base == "" {
		args.Base = "master"
	}
	if strings.TrimSpace(args.Head) == "" {
		return "", fmt.Errorf("head is required")
	}
	if strings.TrimSpace(args.Title) == "" {
		return "", fmt.Errorf("title is required")
	}

	token, err := githubToken()
	if err != nil {
		return "", err
	}
	payload := map[string]any{
		"title": args.Title,
		"head":  args.Head,
		"base":  args.Base,
		"body":  args.Body,
	}
	var out struct {
		HTMLURL string `json:"html_url"`
		Number  int    `json:"number"`
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls", githubOwner(), args.Repo)
	status, body, err := githubJSON(ctx, http.MethodPost, url, token, payload, &out)
	if err != nil {
		return "", err
	}
	if status < 200 || status > 299 {
		return "", fmt.Errorf("github api returned %d: %s", status, strings.TrimSpace(string(body)))
	}
	return fmt.Sprintf("Pull request #%d created: %s", out.Number, out.HTMLURL), nil
}

func githubJSON(ctx context.Context, method, url, token string, payload any, target any) (int, []byte, error) {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, err
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}
	if resp.StatusCode >= 200 && resp.StatusCode <= 299 && target != nil {
		if err := json.Unmarshal(data, target); err != nil {
			return 0, nil, err
		}
	}
	return resp.StatusCode, data, nil
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		command := redactGitSecrets(strings.Join(args, " "))
		output := redactGitSecrets(strings.TrimSpace(string(out)))
		return string(out), fmt.Errorf("git %s failed: %w\n%s", command, err, output)
	}
	return string(out), nil
}

func redactGitSecrets(text string) string {
	token := os.Getenv("GITHUB_TOKEN")
	text = redactSecret(text, token)
	if token != "" {
		text = redactSecret(text, githubGitAuthHeader(token))
	}
	return text
}

func redactSecret(text, secret string) string {
	if secret == "" {
		return text
	}
	return strings.ReplaceAll(text, secret, "<redacted>")
}

func githubGitAuthHeader(token string) string {
	value := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + token))
	return "AUTHORIZATION: Basic " + value
}

func workspaceDir() (string, error) {
	if value := os.Getenv("GITHUB_DEMO_WORKSPACE"); value != "" {
		return filepath.Abs(value)
	}
	return os.Getwd()
}

func githubOwner() string {
	if value := os.Getenv("GITHUB_OWNER"); value != "" {
		return value
	}
	return defaultOwner
}

func githubToken() (string, error) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return "", fmt.Errorf("GITHUB_TOKEN is required")
	}
	return token, nil
}
