# pig

My agent configuration for [PiG](https://pi-in-go.dev/). This repo is the single source of truth: edit here, never in PiG's config folder.

## Layout

`<root>` is PiG's configuration root: `$PIG_HOME`, else `$XDG_CONFIG_HOME/pig`, else `~/.pig` ([docs](https://pi-in-go.dev/docs/latest/configuration/)). On this machine `XDG_CONFIG_HOME` is set, so it is `~/.config/pig`.

| Repo path | Installed to | Loaded as |
|---|---|---|
| `skills/<name>/SKILL.md` | `<root>/agent/skills/` (symlink) | `/skill:<name>` |
| `prompts/<name>.md` | `<root>/agent/prompts/` (symlink) | `/<name>` |
| `piglets/<name>.yaml` | nothing; run by repo path | `pig --piglet ~/code/pig/piglets/<name>.yaml` |
| `piglets/extensions/<name>/` | nothing; a Piglet loads it | only inside that Piglet |

Piglets run by repo path, not through `pig piglet add`: `add` copies only the YAML, and the copy loses its `local:` extensions. PiG resolves a `local:` origin relative to the Piglet file and refuses paths outside its folder, so a Piglet's extensions live under `piglets/extensions/`.

## Skills

| Skill | What it does |
|---|---|
| `grill` | Interviews you in rounds until every decision is settled, then writes `specs/<topic>.md`. "research N" asks the researcher. |
| `i-have-adhd` | Action-first, numbered, low-tangent replies until "normal mode". |

## Prompts

| Prompt | What it does |
|---|---|
| `/research <question>` | Runs the researcher Piglet and shows its report unchanged. |

## Piglets

| Piglet | What it does |
|---|---|
| `researcher` | Broadly searches the web (Brave), reads up to 10 pages, and returns a detailed summary, recommended next sites, a source table and excerpts for the main agent. Its only tools are `web_search` and `web_fetch` (`piglets/extensions/web`): no bash, no file tools, no MCP, no codemode. `web_fetch` refuses loopback, private and link-local addresses. Spec: `specs/researcher-piglet.md`. |

Run it directly:

```sh
pig --piglet ~/code/pig/piglets/researcher.yaml --no-session -p '<question>'
```

## Install

Requires PiG: `curl -fsSL https://pi-in-go.dev/install.sh | sh`

```sh
git clone <this-repo> ~/code/pig
if [ -n "$PIG_HOME" ]; then PIG_ROOT="$PIG_HOME"
elif [ -n "$XDG_CONFIG_HOME" ]; then PIG_ROOT="$XDG_CONFIG_HOME/pig"
else PIG_ROOT="$HOME/.pig"; fi
mkdir -p "$PIG_ROOT/agent"

# Each fails if the folder already exists; move its contents into the repo first.
ln -s ~/code/pig/skills "$PIG_ROOT/agent/skills"
ln -s ~/code/pig/prompts "$PIG_ROOT/agent/prompts"
```

Check: start `pig`, type `/skill:` and look for `skill:grill [u]`, then type `/res` and look for `/research`.

New skills under `skills/` and prompts under `prompts/` appear automatically. Run `/reload` in an open session.

### Brave Search API key

The researcher's `web_search` uses the [Brave Search API](https://brave.com/search/api/). Create a key there and export it in your shell profile, for example `~/.zshrc`:

```sh
export BRAVE_SEARCH_API_KEY=<your key>
```

The researcher inherits the key from the session that runs it. Restart Paseo (or any long-running PiG) after you add it. Without the key, `web_search` returns an error and the researcher can only open URLs it already knows: the summary then says the key is missing. Keyless DuckDuckGo is not an option: it answered this machine with a bot challenge (HTTP 202).

### Piglets

Nothing to install. Check a Piglet and its extensions after an edit (Go extensions need Go):

```sh
pig piglet validate ~/code/pig/piglets/researcher.yaml
pig install ~/code/pig/piglets/extensions/web --validate-only --json
(cd ~/code/pig/piglets/extensions/web && go test ./...)
```

## Planned

- `skills/spec-to-jira`: turn a `grill` spec into a Jira ticket. `grill` already points to it.
