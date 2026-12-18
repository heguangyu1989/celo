# celo
> Efficiency, at speed.

## Installation

```bash
go install github.com/heguangyu1989/celo@latest
```

## Agent Skill

A standalone [Agent Skill](https://agentskills.io) is published at [`skills/SKILL.md`](skills/SKILL.md). Copy it into your agent's skills directory under `celo/`:

```bash
# Claude Code (global)
mkdir -p ~/.claude/skills/celo
cp skills/SKILL.md ~/.claude/skills/celo/SKILL.md

# Codex / omp / generic .agents layout (global)
mkdir -p ~/.agents/skills/celo
cp skills/SKILL.md ~/.agents/skills/celo/SKILL.md
```

Configure `gitlab_token` in `~/.celo.yaml` (or generate a template with `celo gen-default`) before using GitLab MR commands.