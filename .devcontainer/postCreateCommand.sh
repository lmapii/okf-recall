#!/usr/bin/env bash
# Runs once after the dev container is created, from the workspace folder.
set -euo pipefail

# Volumes are created root-owned; hand them to the dev user.
sudo chown vscode /go/pkg
sudo chown vscode:vscode /home/vscode/.config
sudo chown -R vscode:vscode /home/vscode/.claude /home/vscode/.config/gh /go/pkg/mod

# Fetch modules once go.mod exists.
if [ -f go.mod ]; then
  go mod download
fi

# The superpowers plugin (github.com/obra/superpowers) for Claude Code.
# A no-op if the volume already has it.
claude plugin install superpowers \
  --marketplace anthropics/claude-plugins-official \
  --scope user
