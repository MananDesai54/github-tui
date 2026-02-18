package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 2)

	subtitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#A0A0A0"))

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262"))

	errorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF5555"))

	successStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50FA7B"))

	infoStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8BE9FD"))
)

// Key mappings
type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Select  key.Binding
	Back    key.Binding
	Quit    key.Binding
	Refresh key.Binding
	Open    key.Binding
	Clone   key.Binding
	Action  key.Binding
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Select: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc", "backspace"),
		key.WithHelp("esc", "back"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "refresh"),
	),
	Open: key.NewBinding(
		key.WithKeys("o"),
		key.WithHelp("o", "open"),
	),
	Clone: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "clone"),
	),
	Action: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "actions"),
	),
}

// Screen types
type screen int

const (
	mainMenuScreen screen = iota
	reposListScreen
	repoMenuScreen
	repoIssuesScreen
	repoPRsScreen
	repoWorkflowsScreen
	repoActionsScreen
	repoReleasesScreen
	prDetailScreen
	prActionsScreen
	workflowActionsScreen
	workflowLogsScreen
)

// Action result types
type actionResult struct {
	success bool
	message string
}

// Data models
type Repository struct {
	FullName        string `json:"full_name"`
	Name            string `json:"name"`
	Owner           struct {
		Login string `json:"login"`
	} `json:"owner"`
	RepoDescription string `json:"description"`
	Private         bool   `json:"private"`
	Visibility      string `json:"visibility"`
	UpdatedAt       string `json:"updated_at"`
	PushedAt        string `json:"pushed_at"`
	StargazersCount int    `json:"stargazers_count"`
	ForksCount      int    `json:"forks_count"`
	OpenIssuesCount int    `json:"open_issues_count"`
	Language        string `json:"language"`
	DefaultBranch   string `json:"default_branch"`
	HTMLURL         string `json:"html_url"`
	SSHURL          string `json:"ssh_url"`
}

func (r Repository) Title() string {
	icon := "📁"
	if r.Private {
		icon = "🔒"
	}
	return fmt.Sprintf("%s %s", icon, r.FullName)
}
func (r Repository) Description() string {
	lang := r.Language
	if lang == "" {
		lang = "no lang"
	}
	if r.RepoDescription == "" {
		return fmt.Sprintf("⭐ %d | 🍴 %d | 🐛 %d | %s", r.StargazersCount, r.ForksCount, r.OpenIssuesCount, lang)
	}
	desc := r.RepoDescription
	if len(desc) > 40 {
		desc = desc[:37] + "..."
	}
	return fmt.Sprintf("%s | ⭐ %d | %s", desc, r.StargazersCount, lang)
}
func (r Repository) FilterValue() string { return r.FullName }

type Issue struct {
	Number    int    `json:"number"`
	IssueTitle string `json:"title"`
	State     string `json:"state"`
	Author    struct {
		Login string `json:"login"`
	} `json:"user"`
	UpdatedAt string `json:"updated_at"`
	Labels    []struct {
		Name string `json:"name"`
	} `json:"labels"`
	HTMLURL string `json:"html_url"`
}

func (i Issue) Title() string {
	state := "🟢"
	if i.State == "closed" {
		state = "🔴"
	}
	return fmt.Sprintf("%s #%d %s", state, i.Number, i.IssueTitle)
}
func (i Issue) Description() string {
	labels := ""
	if len(i.Labels) > 0 {
		labelNames := []string{}
		for _, l := range i.Labels {
			labelNames = append(labelNames, l.Name)
		}
		labels = fmt.Sprintf(" [%s]", strings.Join(labelNames, ", "))
	}
	return fmt.Sprintf("%s%s", i.Author.Login, labels)
}
func (i Issue) FilterValue() string { return i.IssueTitle }

type PullRequest struct {
	Number    int    `json:"number"`
	PRTitle   string `json:"title"`
	State     string `json:"state"`
	Author    struct {
		Login string `json:"login"`
	} `json:"user"`
	UpdatedAt   string `json:"updated_at"`
	Draft       bool   `json:"draft"`
	HTMLURL     string `json:"html_url"`
	Head        struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
	Base        struct {
		Ref string `json:"ref"`
	} `json:"base"`
	Mergeable   bool   `json:"mergeable"`
	MergeCommitSHA string `json:"merge_commit_sha"`
}

func (p PullRequest) Title() string {
	status := "🟢"
	if p.State == "closed" {
		status = "🔴"
	}
	if p.State == "merged" {
		status = "🟣"
	}
	if p.Draft {
		return fmt.Sprintf("%s 📝 #%d %s", status, p.Number, p.PRTitle)
	}
	return fmt.Sprintf("%s #%d %s", status, p.Number, p.PRTitle)
}
func (p PullRequest) Description() string {
	return fmt.Sprintf("%s → %s by %s", p.Head.Ref, p.Base.Ref, p.Author.Login)
}
func (p PullRequest) FilterValue() string { return p.PRTitle }

type Workflow struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Path  string `json:"path"`
	State string `json:"state"`
}

func (w Workflow) Title() string {
	icon := "⚙️"
	if w.State == "active" {
		icon = "✅"
	}
	return fmt.Sprintf("%s %s", icon, w.Name)
}
func (w Workflow) Description() string {
	return w.Path
}
func (w Workflow) FilterValue() string { return w.Name }

type WorkflowRun struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Branch     string `json:"head_branch"`
	Event      string `json:"event"`
	UpdatedAt  string `json:"updated_at"`
	HTMLURL    string `json:"html_url"`
	RunNumber  int    `json:"run_number"`
}

func (wr WorkflowRun) Title() string {
	icon := "⏳"
	if wr.Conclusion == "success" {
		icon = "✅"
	} else if wr.Conclusion == "failure" {
		icon = "❌"
	} else if wr.Conclusion == "cancelled" {
		icon = "🚫"
	}
	return fmt.Sprintf("%s #%d %s", icon, wr.RunNumber, wr.Name)
}
func (wr WorkflowRun) Description() string {
	return fmt.Sprintf("%s • %s • %s", wr.Branch, wr.Event, wr.Status)
}
func (wr WorkflowRun) FilterValue() string { return wr.Name }

type Release struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	PublishedAt string `json:"published_at"`
	Author      struct {
		Login string `json:"login"`
	} `json:"author"`
	HTMLURL string `json:"html_url"`
}

func (r Release) Title() string {
	return fmt.Sprintf("🏷️ %s", r.TagName)
}
func (r Release) Description() string {
	if r.Name != "" && r.Name != r.TagName {
		return r.Name
	}
	return r.Author.Login
}
func (r Release) FilterValue() string { return r.TagName }

type MenuItem struct {
	ItemTitle   string
	ItemDesc    string
	Action      func() tea.Msg
}

func (m MenuItem) Title() string       { return m.ItemTitle }
func (m MenuItem) Description() string { return m.ItemDesc }
func (m MenuItem) FilterValue() string { return m.ItemTitle }

// Application state
type model struct {
	screen          screen
	list            list.Model
	spinner         spinner.Model
	loading         bool
	err             error
	currentRepo     string
	currentUser     string
	selectedPR      *PullRequest
	selectedWorkflow *Workflow
	selectedRun     *WorkflowRun
	actionResult    *actionResult
	width           int
	height          int
}

// Messages
type reposMsg []Repository
type issuesMsg []Issue
type prsMsg []PullRequest
type workflowsMsg []Workflow
type workflowRunsMsg []WorkflowRun
type releasesMsg []Release
type userMsg string
type actionCompleteMsg actionResult
type errMsg struct{ error }

func (e errMsg) Error() string { return e.error.Error() }

// Commands
func getCurrentUser() tea.Msg {
	cmd := exec.Command("gh", "api", "user", "--jq", ".login")
	out, err := cmd.Output()
	if err != nil {
		return errMsg{err}
	}
	return userMsg(strings.TrimSpace(string(out)))
}

func getRepos() tea.Msg {
	cmd := exec.Command("gh", "api", "user/repos", "--paginate", "--jq", 
		`.[] | {full_name: .full_name, name: .name, owner: {login: .owner.login}, description: .description, private: .private, visibility: .visibility, updated_at: .updated_at, pushed_at: .pushed_at, stargazers_count: .stargazers_count, forks_count: .forks_count, open_issues_count: .open_issues_count, language: .language, default_branch: .default_branch, html_url: .html_url, ssh_url: .ssh_url}`)
	out, err := cmd.Output()
	if err != nil {
		return errMsg{err}
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var repos []Repository
	for _, line := range lines {
		if line == "" {
			continue
		}
		var r Repository
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			continue
		}
		repos = append(repos, r)
	}
	return reposMsg(repos)
}

func getRepoIssues(repo string) tea.Msg {
	cmd := exec.Command("gh", "api", fmt.Sprintf("repos/%s/issues", repo), "--paginate", "--jq", 
		`.[] | {number: .number, title: .title, state: .state, user: {login: .user.login}, updated_at: .updated_at, labels: .labels, html_url: .html_url}`)
	out, err := cmd.Output()
	if err != nil {
		return errMsg{err}
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var issues []Issue
	for _, line := range lines {
		if line == "" {
			continue
		}
		var i Issue
		if err := json.Unmarshal([]byte(line), &i); err != nil {
			continue
		}
		issues = append(issues, i)
	}
	return issuesMsg(issues)
}

func getRepoPRs(repo string) tea.Msg {
	cmd := exec.Command("gh", "api", fmt.Sprintf("repos/%s/pulls", repo), "--paginate", "--jq", 
		`.[] | {number: .number, title: .title, state: .state, user: {login: .user.login}, updated_at: .updated_at, draft: .draft, html_url: .html_url, head: {ref: .head.ref, sha: .head.sha}, base: {ref: .base.ref}, mergeable: .mergeable, merge_commit_sha: .merge_commit_sha}`)
	out, err := cmd.Output()
	if err != nil {
		return errMsg{err}
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var prs []PullRequest
	for _, line := range lines {
		if line == "" {
			continue
		}
		var p PullRequest
		if err := json.Unmarshal([]byte(line), &p); err != nil {
			continue
		}
		prs = append(prs, p)
	}
	return prsMsg(prs)
}

func getRepoWorkflows(repo string) tea.Msg {
	cmd := exec.Command("gh", "api", fmt.Sprintf("repos/%s/actions/workflows", repo), "--jq", ".workflows[] | {id: .id, name: .name, path: .path, state: .state}")
	out, err := cmd.Output()
	if err != nil {
		return errMsg{err}
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var workflows []Workflow
	for _, line := range lines {
		if line == "" {
			continue
		}
		var w Workflow
		if err := json.Unmarshal([]byte(line), &w); err != nil {
			continue
		}
		workflows = append(workflows, w)
	}
	return workflowsMsg(workflows)
}

func getRepoWorkflowRuns(repo string) tea.Msg {
	cmd := exec.Command("gh", "api", fmt.Sprintf("repos/%s/actions/runs", repo), "--jq", ".workflow_runs[:30] | .[] | {id: .id, name: .name, status: .status, conclusion: .conclusion, head_branch: .head_branch, event: .event, updated_at: .updated_at, html_url: .html_url, run_number: .run_number}")
	out, err := cmd.Output()
	if err != nil {
		return errMsg{err}
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var runs []WorkflowRun
	for _, line := range lines {
		if line == "" {
			continue
		}
		var wr WorkflowRun
		if err := json.Unmarshal([]byte(line), &wr); err != nil {
			continue
		}
		runs = append(runs, wr)
	}
	return workflowRunsMsg(runs)
}

func getRepoReleases(repo string) tea.Msg {
	cmd := exec.Command("gh", "api", fmt.Sprintf("repos/%s/releases", repo), "--paginate", "--jq", 
		`.[] | {tag_name: .tag_name, name: .name, body: .body, published_at: .published_at, author: {login: .author.login}, html_url: .html_url}`)
	out, err := cmd.Output()
	if err != nil {
		return errMsg{err}
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var releases []Release
	for _, line := range lines {
		if line == "" {
			continue
		}
		var r Release
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			continue
		}
		releases = append(releases, r)
	}
	return releasesMsg(releases)
}

// PR Actions
func mergePR(repo string, prNumber int, method string) tea.Msg {
	var cmd *exec.Cmd
	if method == "merge" {
		cmd = exec.Command("gh", "pr", "merge", fmt.Sprintf("%d", prNumber), "--repo", repo, "--merge")
	} else if method == "squash" {
		cmd = exec.Command("gh", "pr", "merge", fmt.Sprintf("%d", prNumber), "--repo", repo, "--squash")
	} else {
		cmd = exec.Command("gh", "pr", "merge", fmt.Sprintf("%d", prNumber), "--repo", repo, "--rebase")
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return actionCompleteMsg{success: false, message: string(out)}
	}
	return actionCompleteMsg{success: true, message: fmt.Sprintf("PR #%d merged successfully", prNumber)}
}

func approvePR(repo string, prNumber int) tea.Msg {
	cmd := exec.Command("gh", "pr", "review", fmt.Sprintf("%d", prNumber), "--repo", repo, "--approve")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return actionCompleteMsg{success: false, message: string(out)}
	}
	return actionCompleteMsg{success: true, message: fmt.Sprintf("PR #%d approved", prNumber)}
}

func requestChangesPR(repo string, prNumber int, body string) tea.Msg {
	var cmd *exec.Cmd
	if body != "" {
		cmd = exec.Command("gh", "pr", "review", fmt.Sprintf("%d", prNumber), "--repo", repo, "--request-changes", "--body", body)
	} else {
		cmd = exec.Command("gh", "pr", "review", fmt.Sprintf("%d", prNumber), "--repo", repo, "--request-changes")
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return actionCompleteMsg{success: false, message: string(out)}
	}
	return actionCompleteMsg{success: true, message: fmt.Sprintf("Changes requested on PR #%d", prNumber)}
}

func closePR(repo string, prNumber int) tea.Msg {
	cmd := exec.Command("gh", "pr", "close", fmt.Sprintf("%d", prNumber), "--repo", repo)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return actionCompleteMsg{success: false, message: string(out)}
	}
	return actionCompleteMsg{success: true, message: fmt.Sprintf("PR #%d closed", prNumber)}
}

func checkoutPR(repo string, prNumber int) tea.Msg {
	cmd := exec.Command("gh", "pr", "checkout", fmt.Sprintf("%d", prNumber), "--repo", repo)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	err := cmd.Run()
	if err != nil {
		return actionCompleteMsg{success: false, message: err.Error()}
	}
	return actionCompleteMsg{success: true, message: fmt.Sprintf("Checked out PR #%d", prNumber)}
}

// Workflow Actions
func triggerWorkflow(repo string, workflowID int, branch string) tea.Msg {
	var cmd *exec.Cmd
	if branch != "" {
		cmd = exec.Command("gh", "workflow", "run", fmt.Sprintf("%d", workflowID), "--repo", repo, "--ref", branch)
	} else {
		cmd = exec.Command("gh", "workflow", "run", fmt.Sprintf("%d", workflowID), "--repo", repo)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return actionCompleteMsg{success: false, message: string(out)}
	}
	return actionCompleteMsg{success: true, message: fmt.Sprintf("Workflow #%d triggered", workflowID)}
}

func cancelWorkflowRun(repo string, runID int) tea.Msg {
	cmd := exec.Command("gh", "run", "cancel", fmt.Sprintf("%d", runID), "--repo", repo)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return actionCompleteMsg{success: false, message: string(out)}
	}
	return actionCompleteMsg{success: true, message: fmt.Sprintf("Run #%d cancelled", runID)}
}

func rerunWorkflow(repo string, runID int) tea.Msg {
	cmd := exec.Command("gh", "run", "rerun", fmt.Sprintf("%d", runID), "--repo", repo)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return actionCompleteMsg{success: false, message: string(out)}
	}
	return actionCompleteMsg{success: true, message: fmt.Sprintf("Run #%d retriggered", runID)}
}

func viewWorkflowLogs(repo string, runID int) tea.Msg {
	cmd := exec.Command("gh", "run", "view", fmt.Sprintf("%d", runID), "--repo", repo, "--log")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Run()
	return nil
}

func openInBrowser(url string) tea.Cmd {
	return func() tea.Msg {
		var cmd *exec.Cmd
		if _, err := exec.LookPath("xdg-open"); err == nil {
			cmd = exec.Command("xdg-open", url)
		} else {
			cmd = exec.Command("open", url)
		}
		cmd.Run()
		return nil
	}
}

func cloneRepo(repo Repository) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("gh", "repo", "clone", repo.FullName)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		cmd.Run()
		return nil
	}
}

// Bubble Tea functions
func initialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4"))

	items := []list.Item{
		MenuItem{ItemTitle: "📁 Repositories", ItemDesc: "Browse all your repos", Action: nil},
		MenuItem{ItemTitle: "⚙️ User Settings", ItemDesc: "View GitHub settings and profile", Action: nil},
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "GitHub TUI"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = titleStyle

	return model{
		screen:           mainMenuScreen,
		list:             l,
		spinner:          s,
		loading:          false,
		selectedPR:       nil,
		selectedWorkflow: nil,
		selectedRun:      nil,
		actionResult:     nil,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		getCurrentUser,
		m.spinner.Tick,
	)
}

func showRepoMenu(repo string) []list.Item {
	return []list.Item{
		MenuItem{ItemTitle: "🐛 Issues", ItemDesc: "View open issues", Action: nil},
		MenuItem{ItemTitle: "🔀 Pull Requests", ItemDesc: "View open pull requests", Action: nil},
		MenuItem{ItemTitle: "⚙️ Actions Workflows", ItemDesc: "View GitHub Actions", Action: nil},
		MenuItem{ItemTitle: "🏃 Recent Runs", ItemDesc: "View recent workflow runs", Action: nil},
		MenuItem{ItemTitle: "🏷️ Releases", ItemDesc: "View releases", Action: nil},
		MenuItem{ItemTitle: "📁 View on GitHub", ItemDesc: "Open repo in browser", Action: nil},
		MenuItem{ItemTitle: "📥 Clone Repository", ItemDesc: "Clone to local machine", Action: nil},
	}
}

func showPRActionsMenu(pr PullRequest) []list.Item {
	items := []list.Item{
		MenuItem{ItemTitle: "👍 Approve", ItemDesc: "Approve this PR", Action: nil},
		MenuItem{ItemTitle: "📝 Request Changes", ItemDesc: "Request changes on this PR", Action: nil},
		MenuItem{ItemTitle: "🔀 Merge", ItemDesc: "Merge the PR (create merge commit)", Action: nil},
		MenuItem{ItemTitle: "🥙 Squash & Merge", ItemDesc: "Squash commits and merge", Action: nil},
		MenuItem{ItemTitle: "🔄 Rebase & Merge", ItemDesc: "Rebase and merge", Action: nil},
		MenuItem{ItemTitle: "📥 Checkout", ItemDesc: "Checkout PR locally", Action: nil},
		MenuItem{ItemTitle: "❌ Close PR", ItemDesc: "Close without merging", Action: nil},
		MenuItem{ItemTitle: "🔗 View on GitHub", ItemDesc: "Open PR in browser", Action: nil},
	}
	return items
}

func showWorkflowActionsMenu(wf Workflow) []list.Item {
	return []list.Item{
		MenuItem{ItemTitle: "▶️ Trigger Workflow", ItemDesc: "Run this workflow manually", Action: nil},
		MenuItem{ItemTitle: "🔗 View on GitHub", ItemDesc: "Open workflow in browser", Action: nil},
	}
}

func showRunActionsMenu(run WorkflowRun) []list.Item {
	items := []list.Item{
		MenuItem{ItemTitle: "📜 View Logs", ItemDesc: "View run logs", Action: nil},
		MenuItem{ItemTitle: "🔄 Rerun", ItemDesc: "Rerun this workflow", Action: nil},
	}
	if run.Status == "in_progress" || run.Status == "queued" || run.Status == "waiting" {
		items = append(items, MenuItem{ItemTitle: "🛑 Cancel", ItemDesc: "Cancel this run", Action: nil})
	}
	items = append(items, MenuItem{ItemTitle: "🔗 View on GitHub", ItemDesc: "Open run in browser", Action: nil})
	return items
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height-4)
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, keys.Back):
			if m.actionResult != nil {
				m.actionResult = nil
				return m, nil
			}
			switch m.screen {
			case mainMenuScreen:
				return m, tea.Quit
			case reposListScreen:
				m.screen = mainMenuScreen
				items := []list.Item{
					MenuItem{ItemTitle: "📁 Repositories", ItemDesc: "Browse all your repos", Action: nil},
					MenuItem{ItemTitle: "⚙️ User Settings", ItemDesc: "View GitHub settings and profile", Action: nil},
				}
				m.list.SetItems(items)
				m.list.Title = "GitHub TUI"
			case repoMenuScreen:
				m.screen = reposListScreen
				m.currentRepo = ""
				m.loading = true
				return m, getRepos
			case prActionsScreen:
				m.screen = repoPRsScreen
				m.selectedPR = nil
				m.loading = true
				return m, func() tea.Msg { return getRepoPRs(m.currentRepo) }
			case workflowActionsScreen:
				m.screen = repoWorkflowsScreen
				m.selectedWorkflow = nil
				return m, nil
			case workflowLogsScreen:
				m.screen = repoActionsScreen
				m.selectedRun = nil
				return m, nil
			default:
				m.screen = repoMenuScreen
				m.list.SetItems(showRepoMenu(m.currentRepo))
				m.list.Title = fmt.Sprintf("📁 %s", m.currentRepo)
			}
			m.err = nil
			return m, nil

		case key.Matches(msg, keys.Refresh):
			m.loading = true
			switch m.screen {
			case reposListScreen:
				return m, getRepos
			case repoIssuesScreen:
				return m, func() tea.Msg { return getRepoIssues(m.currentRepo) }
			case repoPRsScreen, prActionsScreen:
				return m, func() tea.Msg { return getRepoPRs(m.currentRepo) }
			case repoWorkflowsScreen, workflowActionsScreen:
				return m, func() tea.Msg { return getRepoWorkflows(m.currentRepo) }
			case repoActionsScreen, workflowLogsScreen:
				return m, func() tea.Msg { return getRepoWorkflowRuns(m.currentRepo) }
			case repoReleasesScreen:
				return m, func() tea.Msg { return getRepoReleases(m.currentRepo) }
			}
			m.loading = false
			return m, nil
		}

	case userMsg:
		m.currentUser = string(msg)
		m.list.Title = fmt.Sprintf("GitHub TUI - @%s", m.currentUser)
		return m, nil

	case reposMsg:
		m.loading = false
		items := make([]list.Item, len(msg))
		for i, r := range msg {
			items[i] = r
		}
		m.list.SetItems(items)
		m.list.Title = fmt.Sprintf("📁 Repositories (%d)", len(msg))
		m.err = nil
		return m, nil

	case issuesMsg:
		m.loading = false
		items := make([]list.Item, len(msg))
		for i, issue := range msg {
			items[i] = issue
		}
		m.list.SetItems(items)
		m.list.Title = fmt.Sprintf("🐛 Issues: %s (%d)", m.currentRepo, len(msg))
		m.err = nil
		return m, nil

	case prsMsg:
		m.loading = false
		items := make([]list.Item, len(msg))
		for i, pr := range msg {
			items[i] = pr
		}
		m.list.SetItems(items)
		m.list.Title = fmt.Sprintf("🔀 Pull Requests: %s (%d)", m.currentRepo, len(msg))
		m.err = nil
		return m, nil

	case workflowsMsg:
		m.loading = false
		items := make([]list.Item, len(msg))
		for i, w := range msg {
			items[i] = w
		}
		m.list.SetItems(items)
		m.list.Title = fmt.Sprintf("⚙️ Workflows: %s (%d)", m.currentRepo, len(msg))
		m.err = nil
		return m, nil

	case workflowRunsMsg:
		m.loading = false
		items := make([]list.Item, len(msg))
		for i, wr := range msg {
			items[i] = wr
		}
		m.list.SetItems(items)
		m.list.Title = fmt.Sprintf("🏃 Recent Runs: %s (%d)", m.currentRepo, len(msg))
		m.err = nil
		return m, nil

	case releasesMsg:
		m.loading = false
		items := make([]list.Item, len(msg))
		for i, r := range msg {
			items[i] = r
		}
		m.list.SetItems(items)
		m.list.Title = fmt.Sprintf("🏷️ Releases: %s (%d)", m.currentRepo, len(msg))
		m.err = nil
		return m, nil

	case actionCompleteMsg:
		m.loading = false
		m.actionResult = &actionResult{success: msg.success, message: msg.message}
		return m, nil

	case errMsg:
		m.loading = false
		m.err = msg
		return m, nil
	}

	// Handle list selection
	if msg, ok := msg.(tea.KeyMsg); ok && key.Matches(msg, keys.Select) {
		switch m.screen {
		case mainMenuScreen:
			if item, ok := m.list.SelectedItem().(MenuItem); ok {
				switch item.Title() {
				case "📁 Repositories":
					m.screen = reposListScreen
					m.loading = true
					return m, getRepos
				case "⚙️ User Settings":
					return m, openInBrowser(fmt.Sprintf("https://github.com/%s", m.currentUser))
				}
			}
		case reposListScreen:
			if item, ok := m.list.SelectedItem().(Repository); ok {
				m.currentRepo = item.FullName
				m.screen = repoMenuScreen
				m.list.SetItems(showRepoMenu(m.currentRepo))
				m.list.Title = fmt.Sprintf("📁 %s", m.currentRepo)
			}
		case repoMenuScreen:
			if item, ok := m.list.SelectedItem().(MenuItem); ok {
				m.loading = true
				switch item.Title() {
				case "🐛 Issues":
					m.screen = repoIssuesScreen
					return m, func() tea.Msg { return getRepoIssues(m.currentRepo) }
				case "🔀 Pull Requests":
					m.screen = repoPRsScreen
					return m, func() tea.Msg { return getRepoPRs(m.currentRepo) }
				case "⚙️ Actions Workflows":
					m.screen = repoWorkflowsScreen
					return m, func() tea.Msg { return getRepoWorkflows(m.currentRepo) }
				case "🏃 Recent Runs":
					m.screen = repoActionsScreen
					return m, func() tea.Msg { return getRepoWorkflowRuns(m.currentRepo) }
				case "🏷️ Releases":
					m.screen = repoReleasesScreen
					return m, func() tea.Msg { return getRepoReleases(m.currentRepo) }
				case "📁 View on GitHub":
					m.loading = false
					if item, ok := m.list.SelectedItem().(Repository); ok {
						return m, openInBrowser(item.HTMLURL)
					}
					return m, openInBrowser(fmt.Sprintf("https://github.com/%s", m.currentRepo))
				case "📥 Clone Repository":
					m.loading = false
					return m, nil
				}
			}
		case repoPRsScreen:
			if item, ok := m.list.SelectedItem().(PullRequest); ok {
				m.selectedPR = &item
				m.screen = prActionsScreen
				m.list.SetItems(showPRActionsMenu(item))
				m.list.Title = fmt.Sprintf("🔀 PR #%d Actions", item.Number)
			}
		case prActionsScreen:
			if item, ok := m.list.SelectedItem().(MenuItem); ok && m.selectedPR != nil {
				m.loading = true
				switch item.Title() {
				case "👍 Approve":
					return m, func() tea.Msg { return approvePR(m.currentRepo, m.selectedPR.Number) }
				case "📝 Request Changes":
					return m, func() tea.Msg { return requestChangesPR(m.currentRepo, m.selectedPR.Number, "") }
				case "🔀 Merge":
					return m, func() tea.Msg { return mergePR(m.currentRepo, m.selectedPR.Number, "merge") }
				case "🥙 Squash & Merge":
					return m, func() tea.Msg { return mergePR(m.currentRepo, m.selectedPR.Number, "squash") }
				case "🔄 Rebase & Merge":
					return m, func() tea.Msg { return mergePR(m.currentRepo, m.selectedPR.Number, "rebase") }
				case "📥 Checkout":
					m.loading = false
					return m, func() tea.Msg { return checkoutPR(m.currentRepo, m.selectedPR.Number) }
				case "❌ Close PR":
					return m, func() tea.Msg { return closePR(m.currentRepo, m.selectedPR.Number) }
				case "🔗 View on GitHub":
					m.loading = false
					return m, openInBrowser(m.selectedPR.HTMLURL)
				}
			}
		case repoWorkflowsScreen:
			if item, ok := m.list.SelectedItem().(Workflow); ok {
				m.selectedWorkflow = &item
				m.screen = workflowActionsScreen
				m.list.SetItems(showWorkflowActionsMenu(item))
				m.list.Title = fmt.Sprintf("⚙️ Workflow: %s", item.Name)
			}
		case workflowActionsScreen:
			if item, ok := m.list.SelectedItem().(MenuItem); ok && m.selectedWorkflow != nil {
				switch item.Title() {
				case "▶️ Trigger Workflow":
					m.loading = true
					return m, func() tea.Msg { return triggerWorkflow(m.currentRepo, m.selectedWorkflow.ID, "") }
				case "🔗 View on GitHub":
					url := fmt.Sprintf("https://github.com/%s/actions/workflows/%s", m.currentRepo, m.selectedWorkflow.Path)
					return m, openInBrowser(url)
				}
			}
		case repoActionsScreen:
			if item, ok := m.list.SelectedItem().(WorkflowRun); ok {
				m.selectedRun = &item
				m.screen = workflowLogsScreen
				m.list.SetItems(showRunActionsMenu(item))
				m.list.Title = fmt.Sprintf("🏃 Run #%d Actions", item.RunNumber)
			}
		case workflowLogsScreen:
			if item, ok := m.list.SelectedItem().(MenuItem); ok && m.selectedRun != nil {
				switch item.Title() {
				case "📜 View Logs":
					return m, func() tea.Msg {
						viewWorkflowLogs(m.currentRepo, m.selectedRun.ID)
						return nil
					}
				case "🔄 Rerun":
					m.loading = true
					return m, func() tea.Msg { return rerunWorkflow(m.currentRepo, m.selectedRun.ID) }
				case "🛑 Cancel":
					m.loading = true
					return m, func() tea.Msg { return cancelWorkflowRun(m.currentRepo, m.selectedRun.ID) }
				case "🔗 View on GitHub":
					return m, openInBrowser(m.selectedRun.HTMLURL)
				}
			}
		}
	}

	// Handle 'o' key for opening in browser
	if msg, ok := msg.(tea.KeyMsg); ok && key.Matches(msg, keys.Open) {
		switch m.screen {
		case reposListScreen:
			if item, ok := m.list.SelectedItem().(Repository); ok {
				return m, openInBrowser(item.HTMLURL)
			}
		case repoIssuesScreen:
			if item, ok := m.list.SelectedItem().(Issue); ok {
				return m, openInBrowser(item.HTMLURL)
			}
		case repoPRsScreen, prActionsScreen:
			if m.selectedPR != nil {
				return m, openInBrowser(m.selectedPR.HTMLURL)
			}
			if item, ok := m.list.SelectedItem().(PullRequest); ok {
				return m, openInBrowser(item.HTMLURL)
			}
		case repoActionsScreen, workflowLogsScreen:
			if m.selectedRun != nil {
				return m, openInBrowser(m.selectedRun.HTMLURL)
			}
			if item, ok := m.list.SelectedItem().(WorkflowRun); ok {
				return m, openInBrowser(item.HTMLURL)
			}
		case repoReleasesScreen:
			if item, ok := m.list.SelectedItem().(Release); ok {
				return m, openInBrowser(item.HTMLURL)
			}
		}
	}

	// Handle 'c' key for cloning
	if msg, ok := msg.(tea.KeyMsg); ok && key.Matches(msg, keys.Clone) {
		if m.screen == reposListScreen {
			if item, ok := m.list.SelectedItem().(Repository); ok {
				return m, cloneRepo(item)
			}
		}
	}

	// Update list
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.actionResult != nil {
		style := successStyle
		icon := "✅"
		if !m.actionResult.success {
			style = errorStyle
			icon = "❌"
		}
		return fmt.Sprintf("\n\n   %s %s\n\n   Press esc to continue\n", style.Render(icon+" "+m.actionResult.message), "")
	}

	if m.loading {
		return fmt.Sprintf("\n\n   %s Loading...\n\n", m.spinner.View())
	}

	if m.err != nil {
		errMsg := m.err.Error()
		if strings.Contains(errMsg, "authentication") || strings.Contains(errMsg, "401") {
			errMsg = "Not authenticated. Run: gh auth login"
		}
		return fmt.Sprintf("\n\n   %s\n\n   Press esc to go back\n", errorStyle.Render("Error: "+errMsg))
	}

	header := ""
	if m.currentUser != "" {
		header = headerStyle.Render(fmt.Sprintf(" @%s ", m.currentUser))
	}

	helpText := "↑/k up • ↓/j down • enter select • r refresh • o open"
	if m.screen == reposListScreen {
		helpText += " • c clone"
	}
	if m.screen == repoPRsScreen || m.screen == prActionsScreen {
		helpText += " • enter=actions"
	}
	if m.screen == repoActionsScreen || m.screen == workflowLogsScreen {
		helpText += " • enter=run actions"
	}
	helpText += " • esc back • q quit"
	help := helpStyle.Render(helpText)
	
	if header != "" {
		return header + "\n\n" + m.list.View() + "\n" + help
	}
	return m.list.View() + "\n" + help
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
