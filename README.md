# Cubox CLI

A command-line interface for saving content to [Cubox](https://cubox.pro/).

## Installation

### From source

```bash
# Clone this repository
git clone <your-repo-url>
cd cubox-cli

# Install via Go (binary goes to $(go env GOPATH)/bin, or $GOBIN if set)
make install
# Or manually (from repo root):
go install -ldflags "-s -w" .
```

### Install without `go` on your PATH later (user prefix)

Puts `cubox` in `PREFIX/bin` (default `~/.local/bin`):

```bash
make install-prefix
# or: make install-prefix PREFIX="$HOME/.local"
```

Add that directory to your shell `PATH` (see [Use globally](#use-globally)).

### Download pre-built binary

Check the [Releases](https://github.com/yourusername/cubox-cli/releases) page and download the appropriate binary for your system.

## Use globally

After `make install` or `go install`, the `cubox` binary lives under Go’s bin directory. Put it on your `PATH` and load your API URL from every shell.

**1. PATH (recommended)**

With default `GOPATH`, `go install` puts binaries in `$(go env GOPATH)/bin` (usually `~/go/bin`) when `GOBIN` is unset:

```bash
# ~/.zshrc or ~/.bashrc
export PATH="$PATH:$HOME/go/bin"
```

If you use `GOBIN` (check with `go env GOBIN`), add that directory instead. If you used `make install-prefix`, add e.g. `$HOME/.local/bin`.

**2. API env (required for normal use)**

```bash
export CUBOX_API="https://cubox.pro/c/api/save/<your-token>"
```

**3. One-liner snippet you can source**

Copy [`contrib/cubox-env.example`](contrib/cubox-env.example) to `~/.cubox-env`, edit `CUBOX_API` and the `PATH` line you need, then in `~/.zshrc`:

```bash
[ -f ~/.cubox-env ] && . ~/.cubox-env
```

**4. Symlink (optional)**

If you prefer a fixed location (e.g. `/usr/local/bin`) instead of extending `PATH`:

```bash
sudo ln -sf "$(go env GOPATH)/bin/cubox" /usr/local/bin/cubox
# or, if `cubox` is already on PATH:
# sudo ln -sf "$(command -v cubox)" /usr/local/bin/cubox
```

**5. Alias (optional)**

```bash
alias cb='cubox'
```

Aliases are optional; a correct `PATH` is usually enough.

Enable **API** under Cubox Web **Preferences → Extensions → API**, then copy the full save URL (treat it as a secret).

**If `cubox` still says the API is not configured** after editing `~/.zshrc`, run `source ~/.zshrc` or open a new terminal tab—or put the URL in **`~/.config/cubox/api`** (one line, no quotes):

```bash
mkdir -p ~/.config/cubox
chmod 700 ~/.config/cubox
echo 'https://cubox.pro/c/api/save/<your-token>' > ~/.config/cubox/api
chmod 600 ~/.config/cubox/api
```

The CLI reads **`CUBOX_API`** first, then that file.

## Usage

### Basic usage (save a single URL):

```bash
cubox https://example.com
```

### With title and tags:

```bash
cubox https://example.com -title "Example Website" -tags "blog, example, cool"
```

### With description and folder:

```bash
cubox https://example.com -title "Example" -desc "This is an example site" -tags "example" -folder "Inbox"
```

### Save a memo (plain text):

```bash
cubox -memo "Quick idea for later" -tags "idea"
```

### Import RSS feed (all items):

```bash
cubox -rss -tags "rss, blog" https://example.com/feed.xml
```

### RSS import with custom delay between requests (default is 1 second):

```bash
cubox -rss -delay 2 -tags "rss" https://example.com/feed.xml
```

### RSS: import only the first N items (Atom or RSS):

```bash
cubox -rss -rss-limit 5 -tags "blog" https://stephango.com/feed.xml
```

The RSS importer will automatically:
- Extract title, URL, and description from each item
- Add RSS categories as tags to each item
- Include your default tags on all imported items
- Show progress and statistics after import

### Show help:

```bash
cubox -help
```

### Show version:

```bash
cubox -version
```

### Specify API endpoint manually:

```bash
cubox -api "https://cubox.pro/c/api/save/<your-token>" https://example.com
```

## API

This uses the [Cubox Open API](https://help.cubox.cc/save/api/) (**JSON POST only**).

**Endpoint**: `POST https://cubox.pro/c/api/save/<token>` with `Content-Type: application/json`

**Save a URL** (example body):
```json
{
  "type": "url",
  "content": "https://example.com",
  "title": "Optional title",
  "description": "Optional description",
  "tags": ["tag A", "tag B"],
  "folder": "optional folder name"
}
```

**Save a memo** uses `"type": "memo"` and `"content": "your text"`.

## License

MIT
