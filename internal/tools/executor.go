// Edited by nc.ai 0.8.5.4 on new-admin-pc 2026-10-13 10:28:27
// Edited by nc.ai 1.1.4 on macbook 2026-11-08 19:06:15
// Edited by nc.ai 1.2.10 on Papasha 2026-11-14 11:17:08
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"notcursor.ai/app/internal/chatstore"
	"notcursor.ai/app/internal/gitx"
	"notcursor.ai/app/internal/history"
	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/mcp"
	"notcursor.ai/app/internal/projindex"
	"notcursor.ai/app/internal/projmem"
	"notcursor.ai/app/internal/shell"
	"notcursor.ai/app/internal/sshx"
	"notcursor.ai/app/internal/workspace"
)

// Registry executes tool calls against workspace services.
type Registry struct {
	WS       *workspace.Manager
	SSHDir   string
	Git      *gitx.Service
	SSH      *sshx.Service
	Timeout  time.Duration
	Shell    string // optional; empty = auto-detect
	PlanMode bool
	Jobs     *JobStore
	Todos    *TodoStore
	// WSRoot pins this registry to one project root. A run gets its own copy so
	// switching projects mid-run cannot redirect file/command operations.
	WSRoot string
	// AskUser, when set, blocks until the user answers ask_user.
	AskUser func(ctx context.Context, callID, question string, options []string, recommended int) (string, error)
	// MCPCall routes mcp__<server>__<tool> to the MCP manager. nil = MCP disabled.
	MCPCall func(ctx context.Context, prefixedName, argsJSON string) (string, error)
	// Chats is the chat store; history_search reads past transcripts of the run's
	// project from it. nil = history search unavailable.
	Chats *chatstore.Store
	// DeepSeekKey enables the DeepSeek Search/Fetch API (the same key as the chat
	// provider). Empty = web tools use DuckDuckGo and direct GET.
	DeepSeekKey string
	// WebTools selects the web provider: "" / "auto" | "deepseek" | "duckduckgo".
	WebTools string
	// SwitchProject resolves a project name/path for the switch_project tool and
	// returns the marker JSON. nil = switching unavailable.
	SwitchProject func(ctx context.Context, name, handoff string) (string, error)
	// CreateProject заводит новый проект «под ключ»: папка + git init + первый
	// коммит + репозиторий на хостинге + push + проект в дашборде. Возвращает
	// маркер switch_project, чтобы прогон переехал в новый проект.
	CreateProject func(ctx context.Context, args CreateProjectArgs) (string, error)
	// Pilot is the screen-control bridge. Agent may only start/stop/status.
	Pilot PilotBridge
}

// CreateProjectArgs — параметры инструмента create_project.
type CreateProjectArgs struct {
	Name        string
	Dir         string
	Remote      string // имя хостинга из настроек (Home, work, github) или none
	Owner       string
	Description string
	Private     bool
}

// ForRun returns a per-run copy of the registry bound to root. PlanMode, the
// todo list and the root pin live in the copy, so two projects can be worked on
// at the same time without leaking into each other.
func (r *Registry) ForRun(root string) *Registry {
	if r == nil {
		return nil
	}
	cp := *r
	cp.WSRoot = strings.TrimSpace(root)
	if cp.WSRoot != "" {
		cp.WS = r.WS.Scoped(cp.WSRoot)
	}
	cp.Git = r.Git.WithRoot(cp.WSRoot)
	cp.Todos = NewTodoStore()
	return &cp
}

// ws returns the workspace view for this registry: pinned to the run's project
// when set, otherwise the project the user has open.
func (r *Registry) ws() *workspace.Manager {
	if r == nil {
		return nil
	}
	if strings.TrimSpace(r.WSRoot) != "" {
		return r.WS.Scoped(r.WSRoot)
	}
	return r.WS
}

func NewRegistry(ws *workspace.Manager, sshDir string) *Registry {
	return &Registry{
		WS:      ws,
		SSHDir:  sshDir,
		Git:     gitx.New(ws),
		SSH:     sshx.New(sshDir),
		Timeout: 120 * time.Second,
		Jobs:    NewJobStore(),
		Todos:   NewTodoStore(),
	}
}

// maxCommandTimeout — верхняя граница для timeout_sec из аргументов агента:
// защита от «запусти и забудь» на сутки.
const maxCommandTimeout = 30 * time.Minute

// DangerousTool reports tools that may mutate the system or leave the machine
// when ToolConfirm is enabled.
func DangerousTool(name string) bool {
	switch name {
	case "write_file", "apply_patch", "delete_file", "move_file", "run_terminal", "git_commit", "git_push", "ssh_exec", "pilot_start":
		return true
	default:
		return false
	}
}

// ReadOnlyTool reports tools that can run in parallel with each other.
func ReadOnlyTool(name string) bool {
	switch name {
	case "read_file", "list_dir", "find_files", "glob", "grep", "get_env_info",
		"find_symbol", "project_search", "recall", "history_search",
		"git_status", "git_diff", "git_log", "command_status", "web_search", "fetch_url", "read_lints":
		return true
	default:
		return false
	}
}

// SubagentDefaultTool reports the default read-only allowlist for nested runs
// (tool "task"). Keep this tight — every schema costs tokens in the child prompt.
func SubagentDefaultTool(name string) bool {
	switch name {
	case "read_file", "list_dir", "find_files", "glob", "grep",
		"find_symbol", "project_search", "recall", "history_search",
		"git_status", "git_diff", "git_log", "get_env_info":
		return true
	default:
		return false
	}
}

// SubagentWriteTool is the extra set when Settings → Subagents → allow write.
func SubagentWriteTool(name string) bool {
	switch name {
	case "write_file", "apply_patch", "delete_file", "move_file":
		return true
	default:
		return false
	}
}

func PlanBlocked(name string) bool {
	switch name {
	case "write_file", "apply_patch", "delete_file", "move_file", "run_terminal",
		"git_commit", "git_push", "ssh_exec", "ssh_keygen", "pilot_start":
		return true
	default:
		return false
	}
}

func (r *Registry) Execute(ctx context.Context, call llm.ToolCall) (string, error) {
	name := call.Function.Name
	args := map[string]any{}
	raw := strings.TrimSpace(call.Function.Arguments)
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			return "", fmt.Errorf("invalid tool arguments JSON: %w", err)
		}
	}
	if strings.HasPrefix(name, mcp.NamePrefix) {
		if r.MCPCall == nil {
			return "", fmt.Errorf("MCP is not configured")
		}
		return r.MCPCall(ctx, name, call.Function.Arguments)
	}
	if r.PlanMode && PlanBlocked(name) {
		return "", fmt.Errorf("plan mode: %s is disabled — explore, then present a plan; wait for Act", name)
	}

	switch name {
	case "read_file":
		path, _ := args["path"].(string)
		start := intArg(args, "start_line")
		end := intArg(args, "end_line")
		out, err := r.ws().ReadFileRange(path, start, end)
		if err != nil {
			return "", err
		}
		if start <= 0 && end <= 0 {
			// Файл без диапазона: отдаём голову и подсказываем, как дочитать,
			// иначе 2000-строчный исходник едет в каждый следующий запрос.
			return clipHead(out, toolResultMaxBytes, readFileMaxLines,
				"pass start_line/end_line to read the rest"), nil
		}
		return clipHead(out, toolResultMaxBytes, toolResultMaxLines,
			"read smaller slices with start_line/end_line"), nil
	case "write_file":
		if r.PlanMode {
			return "", fmt.Errorf("plan mode: write_file is disabled")
		}
		path, _ := args["path"].(string)
		content, _ := args["content"].(string)
		op := "Created"
		if abs, rerr := r.ws().Resolve(path); rerr == nil {
			if _, serr := os.Stat(abs); serr == nil {
				op = "Edited"
			}
		}
		if err := r.ws().WriteFile(path, content); err != nil {
			return "", err
		}
		r.stampFileHeader(path, op)
		return fmt.Sprintf("wrote %s (%d bytes)", path, len(content)), nil
	case "delete_file":
		if r.PlanMode {
			return "", fmt.Errorf("plan mode: delete_file is disabled")
		}
		path, _ := args["path"].(string)
		if strings.TrimSpace(path) == "" {
			return "", fmt.Errorf("path is empty")
		}
		if err := r.ws().DeletePath(path); err != nil {
			if os.IsNotExist(err) {
				return fmt.Sprintf("already absent: %s", path), nil
			}
			return "", err
		}
		return fmt.Sprintf("deleted %s", path), nil
	case "move_file":
		if r.PlanMode {
			return "", fmt.Errorf("plan mode: move_file is disabled")
		}
		from, _ := args["from"].(string)
		to, _ := args["to"].(string)
		if strings.TrimSpace(from) == "" || strings.TrimSpace(to) == "" {
			return "", fmt.Errorf("from and to are required")
		}
		if err := r.gitMv(from, to); err == nil {
			r.stampFileHeader(to, "Moved")
			return fmt.Sprintf("moved %s → %s (git)", from, to), nil
		}
		if err := r.ws().MovePath(from, to); err != nil {
			return "", err
		}
		r.stampFileHeader(to, "Moved")
		return fmt.Sprintf("moved %s → %s", from, to), nil
	case "apply_patch":
		if r.PlanMode {
			return "", fmt.Errorf("plan mode: apply_patch is disabled")
		}
		path, _ := args["path"].(string)
		oldStr, _ := args["old_string"].(string)
		newStr, _ := args["new_string"].(string)
		replaceAll, _ := args["replace_all"].(bool)
		if patch, _ := args["patch"].(string); strings.TrimSpace(patch) != "" {
			var err error
			oldStr, newStr, err = ParseSearchReplacePatch(patch)
			if err != nil {
				return "", err
			}
		}
		raw, err := r.ws().ReadFileRaw(path)
		if err != nil {
			return "", err
		}
		next, n, err := ApplySearchReplace(raw, oldStr, newStr, replaceAll)
		if err != nil {
			return "", err
		}
		if err := r.ws().WriteFile(path, next); err != nil {
			return "", err
		}
		r.stampFileHeader(path, "Edited")
		return fmt.Sprintf("patched %s (%d replacement(s), %d → %d bytes)", path, n, len(raw), len(next)), nil
	case "list_dir":
		path, _ := args["path"].(string)
		if path == "" {
			path = "."
		}
		entries, err := r.ws().ListDir(path)
		if err != nil {
			return "", err
		}
		b, _ := json.MarshalIndent(entries, "", "  ")
		return string(b), nil
	case "find_files":
		query, _ := args["query"].(string)
		hits, err := r.ws().FindFiles(query, 40)
		if err != nil {
			return "", err
		}
		if len(hits) == 0 {
			return "(no files matched)", nil
		}
		return strings.Join(hits, "\n"), nil
	case "glob":
		pattern, _ := args["pattern"].(string)
		searchDir, _ := args["path"].(string)
		limit := intArg(args, "head_limit")
		hits, err := r.ws().Glob(pattern, searchDir, limit)
		if err != nil {
			return "", err
		}
		if len(hits) == 0 {
			return "(no files matched)", nil
		}
		return strings.Join(hits, "\n"), nil
	case "grep":
		query, _ := args["query"].(string)
		glob, _ := args["path_glob"].(string)
		searchPath, _ := args["path"].(string)
		caseSens, _ := args["case_sensitive"].(bool)
		multiline, _ := args["multiline"].(bool)
		mode, _ := args["output_mode"].(string)
		limit := intArg(args, "head_limit")
		if limit <= 0 {
			limit = 50
		}
		if limit > 200 {
			limit = 200
		}
		hits, err := r.ws().Grep(workspace.GrepOptions{
			Query:         query,
			Path:          searchPath,
			PathGlob:      glob,
			Context:       intArg(args, "context"),
			Before:        intArg(args, "before"),
			After:         intArg(args, "after"),
			CaseSensitive: caseSens,
			Multiline:     multiline,
			OutputMode:    mode,
			Limit:         limit,
		})
		if err != nil {
			return "", err
		}
		out := workspace.FormatGrepHitsMode(hits, mode)
		if len(hits) >= limit {
			out += fmt.Sprintf("\n(truncated; at least %d matches — narrow path, path_glob or query)", limit)
		}
		return clipHead(out, toolResultMaxBytes, toolResultMaxLines,
			"narrow path, path_glob or query"), nil
	case "get_env_info":
		return r.envInfo(), nil
	case "find_symbol":
		pattern, _ := args["name"].(string)
		if strings.TrimSpace(pattern) == "" {
			pattern, _ = args["query"].(string)
		}
		if strings.TrimSpace(pattern) == "" {
			return "", fmt.Errorf("name is required")
		}
		found, err := r.searchIndexes(intArg(args, "limit"), func(idx *projindex.Index, limit int) []projindex.Hit {
			return idx.FindSymbol(pattern, limit)
		})
		if err != nil {
			return "", err
		}
		hits := filterHits(found, stringArg(args, "path"))
		if len(hits) == 0 {
			return fmt.Sprintf("(no symbol matched %q — try project_search with the concept, then grep)", pattern), nil
		}
		return projindex.FormatHits(hits), nil
	case "history_search":
		query, _ := args["query"].(string)
		if strings.TrimSpace(query) == "" {
			return "", fmt.Errorf("query is required")
		}
		project, err := r.chatProjectKey()
		if err != nil {
			return "", err
		}
		hits := history.New(r.Chats).Search(project, query, intArg(args, "limit"))
		if len(hits) == 0 {
			return "(no past chat in this project matched — try other words, or recall)", nil
		}
		return history.Format(hits), nil
	case "remember":
		text, _ := args["text"].(string)
		if strings.TrimSpace(text) == "" {
			text, _ = args["note"].(string)
		}
		root, err := r.chatProjectKey()
		if err != nil {
			return "", err
		}
		n, rerr := projmem.Default().Remember(root, text, stringSlice(args["refs"]))
		if rerr != nil {
			return "", rerr
		}
		return fmt.Sprintf("remembered %s: %s", n.ID, n.Text), nil
	case "recall":
		root, err := r.chatProjectKey()
		if err != nil {
			return "", err
		}
		notes := projmem.Default().Recall(root, stringArg(args, "query"), intArg(args, "limit"))
		if len(notes) == 0 {
			return "(project memory is empty for this query — save a fact with remember)", nil
		}
		return projmem.FormatNotesWith(root, notes, r.memoryResolver()), nil
	case "forget":
		root, err := r.chatProjectKey()
		if err != nil {
			return "", err
		}
		id := stringArg(args, "id")
		if id == "" {
			id = stringArg(args, "text")
		}
		if !projmem.Default().Forget(root, id) {
			return "", fmt.Errorf("no such note: %s", id)
		}
		return "forgotten " + id, nil
	case "project_search":
		query, _ := args["query"].(string)
		if strings.TrimSpace(query) == "" {
			return "", fmt.Errorf("query is required")
		}
		found, err := r.searchIndexes(intArg(args, "limit"), func(idx *projindex.Index, limit int) []projindex.Hit {
			return idx.Search(query, limit)
		})
		if err != nil {
			return "", err
		}
		hits := filterHits(found, stringArg(args, "path"))
		if len(hits) == 0 {
			return fmt.Sprintf("(no index hit for %q — fall back to grep)", query), nil
		}
		return projindex.FormatHits(hits), nil
	case "run_terminal":
		if r.PlanMode {
			return "", fmt.Errorf("plan mode: run_terminal is disabled")
		}
		cmd, _ := args["command"].(string)
		if strings.ContainsAny(cmd, "\r\n") {
			return "", fmt.Errorf("command must be a single line (no newlines)")
		}
		relCwd, _ := args["cwd"].(string)
		cwd, err := r.ws().PrimaryRoot()
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(relCwd) == "" || relCwd == "." {
			// В рабочем пространстве из нескольких папок «просто команда» была бы
			// запущена в первой из них — почти всегда не там, где нужно модели.
			if fs, ferr := r.folders(); ferr == nil && len(fs) > 1 {
				names := make([]string, 0, len(fs))
				for _, f := range fs {
					names = append(names, f.Name)
				}
				return "", fmt.Errorf("в рабочем пространстве несколько папок (%s): передайте cwd — имя папки, в которой запускать команду", strings.Join(names, ", "))
			}
		}
		if strings.TrimSpace(relCwd) != "" && relCwd != "." {
			full, err := r.ws().Resolve(relCwd)
			if err != nil {
				return "", fmt.Errorf("cwd: %w", err)
			}
			st, err := os.Stat(full)
			if err != nil || !st.IsDir() {
				return "", fmt.Errorf("cwd is not a directory: %s", relCwd)
			}
			cwd = full
		}
		timeout := r.Timeout
		if sec := intArg(args, "timeout_sec"); sec > 0 {
			timeout = time.Duration(sec) * time.Second
		}
		if timeout > maxCommandTimeout {
			timeout = maxCommandTimeout
		}
		bg, _ := args["is_background"].(bool)
		if bg {
			if r.Jobs == nil {
				r.Jobs = NewJobStore()
			}
			id, err := r.Jobs.Start(cmd, cwd, r.Shell, timeout)
			if err != nil {
				return "", err
			}
			rel := relCwd
			if rel == "" {
				rel = "."
			}
			return fmt.Sprintf("started background job %s in %s\nUse command_status with this id.", id, filepath.ToSlash(rel)), nil
		}
		res, err := shell.Run(ctx, cmd, cwd, r.Shell, timeout)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("exit=%d\nstdout:\n%s\nstderr:\n%s",
			res.ExitCode,
			clipSplit(res.Stdout, toolResultMaxBytes, toolResultMaxLines, "narrow the command or use command_status with char_count"),
			clipSplit(res.Stderr, toolResultMaxBytes, toolResultMaxLines, "narrow the command")), nil
	case "command_status":
		id, _ := args["id"].(string)
		prio, _ := args["output_priority"].(string)
		if r.Jobs == nil {
			return "", fmt.Errorf("no background jobs")
		}
		return r.Jobs.Status(id, intArg(args, "wait_sec"), intArg(args, "char_count"), prio)
	case "todo_write":
		merge, _ := args["merge"].(bool)
		rawTodos := args["todos"]
		b, _ := json.Marshal(rawTodos)
		var incoming []Todo
		if err := json.Unmarshal(b, &incoming); err != nil {
			return "", fmt.Errorf("todos: %w", err)
		}
		if r.Todos == nil {
			r.Todos = NewTodoStore()
		}
		items, err := r.Todos.Apply(merge, incoming)
		if err != nil {
			return "", err
		}
		return formatTodos(items), nil
	case "pilot_start", "pilot_stop", "pilot_status":
		return r.execPilot(ctx, name, args)
	case "ask_user":
		q, _ := args["question"].(string)
		if strings.TrimSpace(q) == "" {
			return "", fmt.Errorf("question is empty")
		}
		var opts []string
		if raw, ok := args["options"].([]any); ok {
			for _, v := range raw {
				if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
					opts = append(opts, s)
				}
			}
		}
		if r.AskUser == nil {
			return "", fmt.Errorf("ask_user is not available")
		}
		// 0-based index of the option the agent recommends; -1 when it did not
		// pick one (the UI then falls back to a «рекомендую» marker in the text).
		recommended := -1
		switch v := args["recommended"].(type) {
		case float64:
			recommended = int(v)
		case int:
			recommended = v
		}
		return r.AskUser(ctx, call.ID, q, opts, recommended)
	case "switch_project":
		name, _ := args["project"].(string)
		handoff, _ := args["handoff"].(string)
		if r.SwitchProject == nil {
			return "", fmt.Errorf("переключение проектов недоступно")
		}
		return r.SwitchProject(ctx, name, handoff)
	case "create_project":
		if r.CreateProject == nil {
			return "", fmt.Errorf("создание проектов недоступно")
		}
		private := true
		if v, ok := args["private"].(bool); ok {
			private = v
		}
		return r.CreateProject(ctx, CreateProjectArgs{
			Name:        strings.TrimSpace(stringArg(args, "name")),
			Dir:         strings.TrimSpace(stringArg(args, "dir")),
			Remote:      strings.TrimSpace(stringArg(args, "remote")),
			Owner:       strings.TrimSpace(stringArg(args, "owner")),
			Description: strings.TrimSpace(stringArg(args, "description")),
			Private:     private,
		})
	case "read_lints":
		var paths []string
		if raw, ok := args["paths"].([]any); ok {
			for _, v := range raw {
				if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
					paths = append(paths, s)
				}
			}
		}
		if p, _ := args["path"].(string); strings.TrimSpace(p) != "" {
			paths = append(paths, p)
		}
		return r.readLints(paths)
	case "web_search":
		q, _ := args["query"].(string)
		return r.webSearch(ctx, q)
	case "fetch_url":
		u, _ := args["url"].(string)
		return r.webFetch(ctx, u)
	case "git_status":
		ts, err := r.gitTargets(stringArg(args, "repo"), nil, true)
		if err != nil {
			return "", err
		}
		return gitEach(ts, func(t gitTarget) (string, error) { return t.svc.Status() })
	case "git_diff":
		path, _ := args["path"].(string)
		staged, _ := args["staged"].(bool)
		ts, err := r.gitTargets(stringArg(args, "repo"), []string{path}, strings.TrimSpace(path) == "")
		if err != nil {
			return "", err
		}
		out, err := gitEach(ts, func(t gitTarget) (string, error) {
			return t.svc.Diff(t.rel(path), staged)
		})
		if err != nil {
			return "", err
		}
		return clipHead(out, toolResultMaxBytes, toolResultMaxLines,
			"pass path to narrow the diff"), nil
	case "git_log":
		path, _ := args["path"].(string)
		n := intArg(args, "n")
		ts, err := r.gitTargets(stringArg(args, "repo"), []string{path}, false)
		if err != nil {
			return "", err
		}
		return ts[0].svc.Log(n, ts[0].rel(path))
	case "git_commit":
		msg, _ := args["message"].(string)
		paths := stringSlice(args["paths"])
		ts, err := r.gitTargets(stringArg(args, "repo"), paths, false)
		if err != nil {
			return "", err
		}
		if len(paths) > 0 {
			return ts[0].svc.CommitPaths(msg, ts[0].rels(paths))
		}
		return ts[0].svc.Commit(msg)
	case "git_push":
		remote, _ := args["remote"].(string)
		branch, _ := args["branch"].(string)
		ts, err := r.gitTargets(stringArg(args, "repo"), nil, false)
		if err != nil {
			return "", err
		}
		return ts[0].svc.Push(remote, branch)
	case "ssh_exec":
		host, _ := args["host"].(string)
		command, _ := args["command"].(string)
		user, _ := args["user"].(string)
		port := 22
		if p, ok := args["port"].(float64); ok {
			port = int(p)
		}
		keyName, _ := args["key_name"].(string)
		password, _ := args["password"].(string)
		return r.SSH.Exec(host, user, port, keyName, password, command, r.Timeout)
	case "ssh_keygen":
		nameKey, _ := args["name"].(string)
		pub, err := r.SSH.Keygen(nameKey)
		if err != nil {
			return "", err
		}
		return "public key:\n" + pub, nil
	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
}

func intArg(args map[string]any, key string) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	default:
		return 0
	}
}

func stringArg(args map[string]any, key string) string {
	s, _ := args[key].(string)
	return strings.TrimSpace(s)
}

// projectRoot is the key of the run's project (for a Workspace — its service
// folder, not a code folder; use folders()/PrimaryRoot for code paths).
func (r *Registry) projectRoot() (string, error) {
	ws := r.ws()
	if ws == nil {
		return "", fmt.Errorf("no active workspace")
	}
	return ws.ActiveRoot()
}

// chatProjectKey is the key the chat store uses for this project: the run's
// pinned project root, which is exactly what RunAgentInSession passes to
// chatstore. Falls back to the active root outside a pinned run.
func (r *Registry) chatProjectKey() (string, error) {
	if r == nil {
		return "", fmt.Errorf("no registry")
	}
	if key := strings.TrimSpace(r.WSRoot); key != "" {
		return key, nil
	}
	return r.projectRoot()
}

// filterHits keeps hits under a path prefix (the tools' optional `path` arg).
func filterHits(hits []projindex.Hit, prefix string) []projindex.Hit {
	prefix = strings.Trim(strings.TrimSpace(prefix), "/")
	if prefix == "" || prefix == "." {
		return hits
	}
	out := make([]projindex.Hit, 0, len(hits))
	for _, h := range hits {
		if h.File == prefix || strings.HasPrefix(h.File, prefix+"/") {
			out = append(out, h)
		}
	}
	return out
}

func stringSlice(v any) []string {
	switch x := v.(type) {
	case []string:
		out := make([]string, 0, len(x))
		for _, s := range x {
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			s, ok := item.(string)
			if !ok {
				continue
			}
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func (r *Registry) envInfo() string {
	root, _ := r.ws().PrimaryRoot()
	folders, _ := r.folders()
	sh := shell.ResolveShell(r.Shell)
	var b strings.Builder
	fmt.Fprintf(&b, "os=%s\n", runtime.GOOS)
	fmt.Fprintf(&b, "arch=%s\n", runtime.GOARCH)
	fmt.Fprintf(&b, "shell=%s\n", sh)
	if len(folders) > 1 {
		fmt.Fprintf(&b, "workspace_folders=%s\n", workspaceSummary(folders))
	} else if root != "" {
		fmt.Fprintf(&b, "workspace=%s\n", root)
	}
	if v := toolVersion("go", "version"); v != "" {
		fmt.Fprintf(&b, "go=%s\n", v)
	}
	if v := toolVersion("node", "-v"); v != "" {
		fmt.Fprintf(&b, "node=%s\n", v)
	}
	if v := toolVersion("npm", "-v"); v != "" {
		fmt.Fprintf(&b, "npm=%s\n", v)
	}
	if v := toolVersion("python", "--version"); v != "" {
		fmt.Fprintf(&b, "python=%s\n", v)
	} else if v := toolVersion("python3", "--version"); v != "" {
		fmt.Fprintf(&b, "python=%s\n", v)
	}
	if v := os.Getenv("TERM"); v != "" {
		fmt.Fprintf(&b, "term=%s\n", v)
	}
	return strings.TrimSpace(b.String())
}

func toolVersion(bin string, args ...string) string {
	// На холодную npm/Node на Windows отвечают заметно дольше 2 секунд —
	// с коротким лимитом get_env_info рапортовал «тулчейна нет».
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	shell.ConfigureCmd(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Specs returns OpenAI-shaped tool definitions. Plan mode hides mutating tools.
func Specs() []llm.ToolSpec {
	return SpecsFor(false)
}

func SpecsFor(plan bool) []llm.ToolSpec {
	return filterToolSpecs(allToolSpecs(), plan, false, false)
}

// SpecsForLite is a reduced tool set for weak local models (less prefill).
func SpecsForLite(plan bool) []llm.ToolSpec {
	return filterToolSpecs(allToolSpecs(), plan, true, false)
}

// SpecsForLocalExplore is a read-only tool set used after a failed Local turn
// (guessing or broken tool JSON). Keeps write/shell/ssh out of reach.
func SpecsForLocalExplore(plan bool) []llm.ToolSpec {
	return filterToolSpecs(allToolSpecs(), plan, false, true)
}

// SpecsForSubagent is the tool set for a nested task run.
// allowWrite adds patch/write/delete/move; task itself is never included (no recursion).
func SpecsForSubagent(allowWrite bool) []llm.ToolSpec {
	all := allToolSpecs()
	out := make([]llm.ToolSpec, 0, 12)
	for _, s := range all {
		name := s.Function.Name
		if SubagentDefaultTool(name) || (allowWrite && SubagentWriteTool(name)) {
			out = append(out, s)
		}
	}
	return out
}

// TaskToolSpec is the parent-only tool that spawns a nested agent run.
func TaskToolSpec() llm.ToolSpec {
	return fn("task", "Delegate a noisy research/explore job to a nested subagent with its own context. "+
		"Use for long searches across many files so the parent chat stays short. "+
		"Returns a compact summary + file list. The child cannot call task again. "+
		"Prefer one focused task over many tiny ones.", map[string]any{
		"type": "object",
		"properties": map[string]any{
			"description": map[string]any{"type": "string", "description": "Short UI label, e.g. «найти обработку ошибок стрима»"},
			"prompt":      map[string]any{"type": "string", "description": "Full assignment for the subagent (what to find, constraints)"},
			"model":       map[string]any{"type": "string", "description": "Optional model id, or \"auto\" (default)"},
		},
		"required": []string{"description", "prompt"},
	})
}

// WithTaskTool appends the task tool for a parent agent when subagents are enabled.
func WithTaskTool(specs []llm.ToolSpec) []llm.ToolSpec {
	for _, s := range specs {
		if s.Function.Name == "task" {
			return specs
		}
	}
	return append(specs, TaskToolSpec())
}

func filterToolSpecs(all []llm.ToolSpec, plan, lite, explore bool) []llm.ToolSpec {
	out := make([]llm.ToolSpec, 0, len(all))
	for _, s := range all {
		name := s.Function.Name
		if plan && PlanBlocked(name) {
			continue
		}
		if explore && !ExploreTool(name) {
			continue
		}
		if lite && !LiteTool(name) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// ExploreTool is the read-only allowlist for Local recovery turns.
func ExploreTool(name string) bool {
	switch name {
	case "read_file", "list_dir", "glob", "grep", "find_files",
		"find_symbol", "project_search", "remember", "recall", "history_search",
		"git_status", "git_diff", "git_log",
		"ask_user", "get_env_info":
		return true
	default:
		return false
	}
}

// LiteTool is the allowlist for Custom lite mode.
func LiteTool(name string) bool {
	switch name {
	case "read_file", "write_file", "apply_patch",
		"list_dir", "glob", "grep", "find_files",
		"find_symbol", "project_search", "remember", "recall", "history_search",
		"git_status", "git_diff", "git_log",
		"ask_user", "get_env_info":
		return true
	default:
		return false
	}
}

// repoProp — необязательный аргумент git-инструментов: имя папки рабочего
// пространства (как в дереве файлов). Для проекта из одной папки не нужен.
var repoProp = map[string]any{"type": "string", "description": "Workspace folder name; only for multi-folder workspaces"}

func allToolSpecs() []llm.ToolSpec {
	return []llm.ToolSpec{
		fn("read_file", "Read a file. Lines are numbered (N|text) — do not copy those numbers into patches. Optional start_line/end_line (1-based). Prefer workspace-relative paths; absolute paths outside the project are allowed and may ask the user.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":       map[string]any{"type": "string", "description": "Relative (e.g. internal/config/store.go) or absolute (e.g. G:/LLM_Models/readme.txt)"},
				"start_line": map[string]any{"type": "integer", "description": "Optional 1-based start line"},
				"end_line":   map[string]any{"type": "integer", "description": "Optional 1-based end line (inclusive)"},
			},
			"required": []string{"path"},
		}),
		fn("write_file", "Create or overwrite a whole file. Prefer apply_patch for small edits. Absolute paths outside the project ask for confirmation.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":        map[string]any{"type": "string", "description": "Relative or absolute path"},
				"content":     map[string]any{"type": "string"},
				"explanation": map[string]any{"type": "string", "description": "Short why, shown in the approval dialog"},
			},
			"required": []string{"path", "content"},
		}),
		fn("apply_patch", "Apply a precise edit to an existing file. Prefer this over write_file when changing part of a file. Provide old_string+new_string (exact match) OR a patch block with <<<<<<< SEARCH / ======= / >>>>>>> REPLACE.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":        map[string]any{"type": "string", "description": "Relative or absolute path"},
				"old_string":  map[string]any{"type": "string", "description": "Exact text to find (include enough context to be unique)"},
				"new_string":  map[string]any{"type": "string", "description": "Replacement text (may be empty to delete)"},
				"replace_all": map[string]any{"type": "boolean", "description": "Replace every occurrence (default false = exactly one match required)"},
				"patch":       map[string]any{"type": "string", "description": "Optional SEARCH/REPLACE block instead of old_string/new_string"},
			},
			"required": []string{"path"},
		}),
		fn("delete_file", "Delete a file or empty directory. Prefer this over rm in the shell. Absolute paths outside the project ask for confirmation.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":        map[string]any{"type": "string", "description": "Relative or absolute path"},
				"explanation": map[string]any{"type": "string"},
			},
			"required": []string{"path"},
		}),
		fn("move_file", "Rename or move a file (git mv when tracked). Fails if the destination exists. Absolute paths outside the project ask for confirmation.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"from":        map[string]any{"type": "string", "description": "Existing relative or absolute path"},
				"to":          map[string]any{"type": "string", "description": "Destination relative or absolute path"},
				"explanation": map[string]any{"type": "string"},
			},
			"required": []string{"from", "to"},
		}),
		fn("list_dir", "List directory entries. Prefer workspace-relative paths; absolute paths (e.g. G:/LLM_Models) are allowed and may ask the user when outside the project.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": "Relative or absolute directory path"},
			},
		}),
		fn("find_files", "Fuzzy/filename search for paths (by name). Use before read_file when you know part of the filename.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Substring or fuzzy name, e.g. store.go or auth"},
			},
			"required": []string{"query"},
		}),
		fn("glob", "Find files by glob pattern. Prefer this over find_files when you know **/*.go or a directory prefix.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"pattern":    map[string]any{"type": "string", "description": "Glob, e.g. **/*.go or internal/costing/*.go"},
				"path":       map[string]any{"type": "string", "description": "Optional subdirectory (relative or absolute) to search under"},
				"head_limit": map[string]any{"type": "integer", "description": "Max paths (default 80, max 200)"},
			},
			"required": []string{"pattern"},
		}),
		fn("grep", "Ripgrep-like content search. query is a regex (escape special chars). Prefer this over shell rg/grep.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":          map[string]any{"type": "string", "description": "Regex, e.g. func\\s+Routes or foo\\.bar\\("},
				"path":           map[string]any{"type": "string", "description": "Optional file or directory (relative or absolute)"},
				"path_glob":      map[string]any{"type": "string", "description": "Optional glob against relative paths, e.g. **/*.go"},
				"head_limit":     map[string]any{"type": "integer", "description": "Max matches (default 50, max 200)"},
				"context":        map[string]any{"type": "integer", "description": "Lines before/after (like rg -C, 0-10)"},
				"before":         map[string]any{"type": "integer", "description": "Lines before match (rg -B)"},
				"after":          map[string]any{"type": "integer", "description": "Lines after match (rg -A)"},
				"output_mode":    map[string]any{"type": "string", "description": "content (default) | files_with_matches | count"},
				"case_sensitive": map[string]any{"type": "boolean"},
				"multiline":      map[string]any{"type": "boolean", "description": "Let . match newlines"},
			},
			"required": []string{"query"},
		}),
		fn("find_symbol", "Find declarations by name in the project symbol index (Go AST, regex for other languages). Answers «where is X defined» in one call — prefer it over grep+read_file rounds. Substring by default; regex when the pattern has metacharacters. Read the file before editing it.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":  map[string]any{"type": "string", "description": "Symbol name or pattern, e.g. ProjectTree or ^New"},
				"path":  map[string]any{"type": "string", "description": "Optional directory prefix, e.g. internal/agent"},
				"limit": map[string]any{"type": "integer", "description": "Max hits (default 25, max 200)"},
			},
			"required": []string{"name"},
		}),
		fn("project_search", "Rank project symbols and files by a free-form query (identifier, doc comment, path). Use it when you know the concept but not the identifier — «где обработка online/offline», «hex от NDIS». One call usually replaces several grep rounds.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Concept, several words are fine"},
				"path":  map[string]any{"type": "string", "description": "Optional directory prefix"},
				"limit": map[string]any{"type": "integer", "description": "Max hits (default 25)"},
			},
			"required": []string{"query"},
		}),
		fn("history_search", "Search past chats of this project (snippets + chat titles). Use it when the user says «мы это обсуждали», or before re-deriving a decision that was already made in an earlier chat.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Words to look for, several are fine"},
				"limit": map[string]any{"type": "integer", "description": "Max hits (default 8, max 50)"},
			},
			"required": []string{"query"},
		}),
		fn("remember", "Store one durable fact about this project so the next run does not rediscover it: where a thing lives, a decision and why, a gotcha. One short line plus the paths it refers to. Same text updates the existing note instead of duplicating it.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"text": map[string]any{"type": "string", "description": "The fact, one line, e.g. «Порт NDIS = hex от строки Windows NDIS, разбор в internal/netx/ndis.go»"},
				"refs": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Workspace paths this fact is about (they are re-checked for changes)",
				},
			},
			"required": []string{"text"},
		}),
		fn("recall", "Read project facts saved by previous runs (optionally filtered). Notes marked stale refer to files changed after the note was written — verify before relying on them.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Optional filter, e.g. ndis or online offline"},
				"limit": map[string]any{"type": "integer", "description": "Max notes (default 20)"},
			},
		}),
		fn("forget", "Drop a stored project fact by the id shown in recall.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":   map[string]any{"type": "string", "description": "Note id from recall"},
				"text": map[string]any{"type": "string", "description": "Or the exact note text"},
			},
		}),
		fn("get_env_info", "OS, arch, shell, workspace root, and available toolchain versions (go/node/python).", map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}),
		fn("run_terminal", "Run a command in the project shell. Pass cwd instead of cd. Non-interactive only. Long servers: is_background=true then command_status.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command":       map[string]any{"type": "string", "description": "Single line, no newlines; add -y/--yes; no pagers"},
				"cwd":           map[string]any{"type": "string", "description": "Relative directory under the workspace root; with several workspace folders it is required and starts with the folder name (e.g. api/src)"},
				"timeout_sec":   map[string]any{"type": "integer", "description": "Time limit (default 120, max 1800). On timeout the whole process tree is killed — builds and installs that take longer should run with is_background=true"},
				"is_background": map[string]any{"type": "boolean", "description": "Start as a background job (max 8, default limit 30 min) and poll it with command_status"},
				"explanation":   map[string]any{"type": "string", "description": "Short why, shown in the approval dialog"},
			},
			"required": []string{"command"},
		}),
		fn("command_status", "Poll a background run_terminal job by id.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":              map[string]any{"type": "string"},
				"wait_sec":        map[string]any{"type": "integer", "description": "Wait up to this many seconds (0-60) for completion"},
				"char_count":      map[string]any{"type": "integer", "description": "Max output characters (default 4000)"},
				"output_priority": map[string]any{"type": "string", "description": "top | bottom | split"},
			},
			"required": []string{"id"},
		}),
		fn("todo_write", "Create or update the session task list (the user watches it above the thread). merge=true updates by id; merge=false replaces the list. Set an item in_progress when you start it and completed the moment it is done — never leave finished work unmarked. When the whole task is finished, mark all remaining items completed or cancelled (or replace the list with merge=false and []). On merge, omitted content/status are kept from the existing item. Do not narrate todo updates to the user.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"merge": map[string]any{"type": "boolean"},
				"todos": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"id":        map[string]any{"type": "string"},
							"content":   map[string]any{"type": "string"},
							"status":    map[string]any{"type": "string", "description": "pending | in_progress | completed | cancelled"},
							"blockedBy": map[string]any{"type": "string", "description": "id задачи, от которой зависит этот пункт (пусто — можно брать сразу; заполнено — ждёт выполнения указанной задачи)"},
						},
						"required": []string{"id", "content", "status"},
					},
				},
			},
			"required": []string{"todos"},
		}),
		fn("ask_user", "Ask the user a blocking question when a real decision is required. Provide 2–4 options and ALWAYS mark exactly one as recommended via the `recommended` field (0-based index). Do not use for facts you can look up in the repo.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"question": map[string]any{"type": "string"},
				"options": map[string]any{
					"type":  "array",
					"items": map[string]any{"type": "string"},
				},
				"recommended": map[string]any{
					"type":        "integer",
					"description": "0-based index of the recommended option in `options`. When options are provided, always set exactly one; the rest remain the operator's choice.",
				},
			},
			"required": []string{"question"},
		}),
		fn("switch_project", "Переключить текущий проект: прогон завершится, приложение откроет целевой проект и запустит новый прогон с твоим handoff. Используй только когда пользователь просит работать в другом проекте.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"project": map[string]any{"type": "string", "description": "Имя проекта или абсолютный путь"},
				"handoff": map[string]any{"type": "string", "description": "Короткая сводка: что сделано и что делать дальше"},
			},
			"required": []string{"project"},
		}),
		fn("create_project", "Создать новый проект «под ключ»: папка, git init с первым коммитом, пустой репозиторий на git-хостинге из настроек (если указан remote), push и проект в дашборде; затем прогон переезжает в новый проект. Используй, когда пользователь просит «создай репо/проект и выложи на Home / на гитхаб / на work».", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":        map[string]any{"type": "string", "description": "Имя проекта и репозитория (латиницей, без пробелов)"},
				"dir":         map[string]any{"type": "string", "description": "Каталог, где создать папку проекта (пусто — как в диалоге «новый проект»)"},
				"remote":      map[string]any{"type": "string", "description": "Имя хостинга из настроек (например Home, work, github). Пусто — хостинг по умолчанию; none — только локальный репозиторий"},
				"owner":       map[string]any{"type": "string", "description": "Владелец/организация на хостинге (пусто — личный аккаунт токена)"},
				"description": map[string]any{"type": "string", "description": "Описание репозитория (идёт в README и в API хостинга)"},
				"private":     map[string]any{"type": "boolean", "description": "Приватный репозиторий (по умолчанию true)"},
			},
			"required": []string{"name"},
		}),
		fn("read_lints", "Diagnostics for files you just edited. Go: go vet on the package. Call only on files you changed.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"paths": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"path":  map[string]any{"type": "string"},
			},
		}),
		fn("web_search", "Search the public web for current docs, APIs, or facts not in the repo. Results are snippets + URLs.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string"},
			},
			"required": []string{"query"},
		}),
		fn("fetch_url", "Fetch a public http(s) URL as text. Private/loopback/metadata addresses are blocked.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"url": map[string]any{"type": "string"},
			},
			"required": []string{"url"},
		}),
		fn("git_status", "Git status (every folder when the workspace has several)", map[string]any{"type": "object", "properties": map[string]any{"repo": repoProp}}),
		fn("git_diff", "Git diff", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":   map[string]any{"type": "string"},
				"staged": map[string]any{"type": "boolean"},
				"repo":   repoProp,
			},
		}),
		fn("git_log", "Recent commit log (read-only). Call with git_status and git_diff before committing.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"n":    map[string]any{"type": "integer", "description": "How many commits (default 15, max 50)"},
				"path": map[string]any{"type": "string", "description": "Optional path to limit the log"},
				"repo": repoProp,
			},
		}),
		fn("git_commit", "Commit. Pass paths of files you changed. Only when the user explicitly asked to commit.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"message":     map[string]any{"type": "string"},
				"paths":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Files to stage; omit only if you must commit all tracked changes"},
				"repo":        repoProp,
				"explanation": map[string]any{"type": "string"},
			},
			"required": []string{"message"},
		}),
		fn("git_push", "Push to remote using OS git (credential helper / SSH keys in ~/.ssh — no in-app passwords)", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"remote": map[string]any{"type": "string"},
				"branch": map[string]any{"type": "string"},
				"repo":   repoProp,
			},
		}),
		fn("ssh_exec", "Run command on remote host via SSH (keys from ~/.ssh). The connection is reused per host and a dead one is re-opened once, but every call still costs a session on the remote side: plan the whole sequence first (checks, changes, verification) and put it into 1-2 calls, chained with && or ; (PowerShell: ';'), instead of one call per step. Finish by verifying on the remote side.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"host":     map[string]any{"type": "string"},
				"command":  map[string]any{"type": "string"},
				"user":     map[string]any{"type": "string"},
				"port":     map[string]any{"type": "integer"},
				"key_name": map[string]any{"type": "string", "description": "Key filename under ~/.ssh, e.g. id_ed25519"},
				"password": map[string]any{"type": "string"},
			},
			"required": []string{"host", "command"},
		}),
		fn("ssh_keygen", "Generate ed25519 SSH key pair in ~/.ssh", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{"type": "string"},
			},
			"required": []string{"name"},
		}),
	}
}

func fn(name, desc string, params map[string]any) llm.ToolSpec {
	return llm.ToolSpec{
		Type: "function",
		Function: llm.ToolSpecFunction{
			Name:        name,
			Description: desc,
			Parameters:  params,
		},
	}
}
