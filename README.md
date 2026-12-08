# pig

My agent configuration for [PiG](https://pi-in-go.dev/). This repo is the single source of truth: edit here, never in PiG's config folder.

## Layout

`<root>` is PiG's configuration root: `$PIG_HOME`, else `$XDG_CONFIG_HOME/pig`, else `~/.pig` ([docs](https://pi-in-go.dev/docs/latest/configuration/)). On this machine `XDG_CONFIG_HOME` is set, so it is `~/.config/pig`.

| Repo path | Installed to | Loaded as |
|---|---|---|
| `skills/<name>/SKILL.md` | `<root>/agent/skills/` (symlink) | `/skill:<name>` |
| `piglets/<name>.yaml` (planned) | `<root>/piglets/` (copy, via `pig piglet add`) | `pig --piglet <name>` |

## Skills

| Skill | What it does |
|---|---|
| `grill` | Interviews you in rounds until every decision is settled, then writes `specs/<topic>.md`. |

## Install

Requires PiG: `curl -fsSL https://pi-in-go.dev/install.sh | sh`

```sh
git clone <this-repo> ~/code/pig
if [ -n "$PIG_HOME" ]; then PIG_ROOT="$PIG_HOME"
elif [ -n "$XDG_CONFIG_HOME" ]; then PIG_ROOT="$XDG_CONFIG_HOME/pig"
else PIG_ROOT="$HOME/.pig"; fi
mkdir -p "$PIG_ROOT/agent"

# Fails if the skills dir already exists; move its contents into skills/ first.
ln -s ~/code/pig/skills "$PIG_ROOT/agent/skills"
```

Check: start `pig`, type `/skill:` and look for `skill:grill [u]`.

New skills added under `skills/` appear automatically. Run `/reload` in an open session.

### Piglets

`pig piglet add` copies the file, so re-run it after every edit:

```sh
pig piglet add ~/code/pig/piglets/<name>.yaml
pig piglet validate <name>
```

## Planned

- `piglets/researcher.yaml`: read-only web researcher that `grill` calls for "research N". Search package not chosen yet.
- `skills/spec-to-jira`: turn a `grill` spec into a Jira ticket. `grill` already points to it.
