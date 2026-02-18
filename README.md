# GitHub TUI

A beautiful terminal user interface for GitHub built with Go and Bubble Tea with full interactive capabilities.

## Features

### Repository Navigation
- 📁 Browse all YOUR repositories (including orgs)
- 🔍 Filter/search repositories
- 📥 Clone repositories
- 🔗 Open in browser

### Interactive PR Management
Select any PR to access actions:
- 👍 **Approve** - Approve the PR
- 📝 **Request Changes** - Request changes with optional comment
- 🔀 **Merge** - Create merge commit
- 🥙 **Squash & Merge** - Squash and merge
- 🔄 **Rebase & Merge** - Rebase and merge
- 📥 **Checkout** - Checkout PR locally (runs `gh pr checkout`)
- ❌ **Close** - Close PR without merging
- 🔗 **View on GitHub** - Open in browser

### Interactive Workflow Management
**Workflows Screen:**
- ▶️ **Trigger Workflow** - Manually run a workflow
- 🔗 **View on GitHub** - Open workflow file

**Workflow Runs Screen:**
- 📜 **View Logs** - View run logs (opens in terminal)
- 🔄 **Rerun** - Rerun a failed/cancelled workflow
- 🛑 **Cancel** - Cancel running/queued workflows
- 🔗 **View on GitHub** - Open run details

### Repository Details
- 🐛 **Issues** - View and filter issues
- 🔀 **Pull Requests** - Interactive PR management
- ⚙️ **Actions Workflows** - Trigger and manage workflows
- 🏃 **Recent Runs** - View and manage workflow runs
- 🏷️ **Releases** - View releases

## Navigation Flow

```
Main Menu
├── 📁 Repositories → List all YOUR repos
│   └── Select Repo → Repo Menu
│       ├── 🐛 Issues
│       ├── 🔀 Pull Requests → Select PR → PR Actions Menu
│       │   ├── 👍 Approve
│       │   ├── 📝 Request Changes
│       │   ├── 🔀 Merge / 🥙 Squash / 🔄 Rebase
│       │   ├── 📥 Checkout
│       │   └── ❌ Close
│       ├── ⚙️ Actions Workflows → Select Workflow → Workflow Actions
│       │   └── ▶️ Trigger
│       ├── 🏃 Recent Runs → Select Run → Run Actions
│       │   ├── 📜 View Logs
│       │   ├── 🔄 Rerun
│       │   └── 🛑 Cancel
│       ├── 🏷️ Releases
│       ├── 📁 View on GitHub
│       └── 📥 Clone Repository
│
└── ⚙️ User Settings → Open GitHub profile
```

## Prerequisites

- [GitHub CLI](https://cli.github.com/) (`gh`) must be installed and authenticated
- Go 1.18+ (for building from source)
- Appropriate permissions for actions (e.g., to merge PRs, you need write access)

## Installation

### From Source

```bash
cd github-tui
go build -o github-tui
```

### Install to PATH

```bash
cd github-tui
go install
# Or manually:
cp github-tui /usr/local/bin/
```

## Usage

```bash
./github-tui
```

## Keybindings

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `Enter` | Select item / Open actions menu |
| `Esc` / `Backspace` | Go back / quit at main menu |
| `r` | Refresh data |
| `o` | Open item in browser |
| `c` | Clone repository (in repo list) |
| `/` | Filter/Search |
| `q` / `Ctrl+C` | Quit |

## Interactive Actions

### PR Actions
When viewing PRs, press **Enter** on any PR to open the actions menu:

**Merge Options:**
- Regular merge (preserves all commits)
- Squash & merge (combines into one commit)
- Rebase & merge (rebases then merges)

**Review Actions:**
- Approve: Instantly approve the PR
- Request Changes: Request changes (opens interactive prompt for comment)

**Other:**
- Checkout: Runs `gh pr checkout` to switch to PR branch locally
- Close: Closes PR without merging

### Workflow Actions

**Triggering Workflows:**
1. Select "⚙️ Actions Workflows" from repo menu
2. Press **Enter** on a workflow
3. Select "▶️ Trigger Workflow"

**Managing Runs:**
1. Select "🏃 Recent Runs" from repo menu
2. Press **Enter** on a run
3. Choose action:
   - View Logs: Opens logs in terminal (exit with `q`)
   - Rerun: Retriggers the workflow
   - Cancel: Stops running/queued workflows

## Repository Display

Each repository shows:
- 🔒 for private repos, 📁 for public
- Full name (owner/repo)
- Description (truncated)
- Star count ⭐
- Language
- Open issues count 🐛
- Fork count 🍴

## Troubleshooting

### "Not authenticated" error
Run: `gh auth login`

### No repositories showing
1. Check auth: `gh auth status`
2. Verify API access: `gh api user/repos`
3. Ensure your token has `repo` scope

### Permission denied errors
Some actions require specific permissions:
- **Merge/Approve PRs**: Write access to repo
- **Trigger Workflows**: Actions write permission
- **Cancel Runs**: Actions write permission

Run `gh auth refresh -s repo -s workflow` to update permissions.

### Action fails silently
Check that you have the right permissions. The TUI will show success/error messages after each action.

## Security Notes

- All actions use the authenticated `gh` CLI
- No GitHub tokens are stored in the TUI
- Actions respect your GitHub permissions
- Merge actions require confirmation (via menu selection)

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - UI components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styling

## License

MIT
