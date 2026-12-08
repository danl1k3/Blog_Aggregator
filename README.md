# Gator 🐊

**Gator** is a command-line RSS feed aggregator written in Go and backed by PostgreSQL.
It lets you register users, add RSS feeds, follow the feeds you care about, and run a
long-lived aggregator that keeps fetching new posts in the background. You can then
browse the latest posts from your followed feeds right in your terminal.

## Table of Contents

- [Features](#features)
- [Requirements](#requirements)
- [Installation](#installation)
- [Configuration](#configuration)
- [Database Setup](#database-setup)
- [Usage](#usage)
- [Commands](#commands)
- [Example Workflow](#example-workflow)
- [Project Structure](#project-structure)
- [Development](#development)

## Features

- Multi-user support, with the current user stored in a local config file
- Add RSS feeds and follow or unfollow feeds that other users added
- A background aggregator (`agg`) that fetches feeds on a fixed interval and saves posts to Postgres
- Browse the most recent posts from every feed you follow

## Requirements

You need these installed to run Gator:

| Tool | Why | Install |
|------|-----|---------|
| [Go](https://go.dev/doc/install) 1.27+ | Builds and installs the CLI | <https://go.dev/doc/install> |
| [PostgreSQL](https://www.postgresql.org/download/) 15+ | Stores users, feeds, follows and posts | <https://www.postgresql.org/download/> |
| [Goose](https://github.com/pressly/goose) | Runs the database migrations | `go install github.com/pressly/goose/v3/cmd/goose@latest` |

Check that everything is available:

```bash
go version
psql --version
goose --version
```

## Installation

Install the CLI with `go install`:

```bash
go install github.com/danl1k3/blog_gator@latest
```

This builds the program and puts the binary in `$(go env GOPATH)/bin` (usually `~/go/bin`).
Make sure that directory is on your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

> **Note:** The binary is named after the module, so the command is `blog_gator`.
> If you'd rather type `gator`, add an alias: `alias gator=blog_gator`.
> The examples below use `gator`.

## Configuration

Gator reads its settings from a JSON file in your home directory: `~/.gatorconfig.json`.
Create it by hand before the first run:

```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
```

| Field | Description |
|-------|-------------|
| `db_url` | Postgres connection string. Replace the user, password, host, port and database name with your own. |
| `current_user_name` | Set automatically by `register` and `login`. You don't need to add it yourself. |

## Database Setup

1. **Start Postgres** (on Linux/WSL):

   ```bash
   sudo service postgresql start
   ```

2. **Create the database:**

   ```bash
   sudo -u postgres psql -c "CREATE DATABASE gator;"
   ```

3. **Run the migrations** from the project root to build the schema
   (tables `users`, `feeds`, `feed_follows`, and `posts`):

   ```bash
   cd sql/schema
   goose postgres "postgres://postgres:postgres@localhost:5432/gator" up
   ```

   To roll back the most recent migration, run `goose ... down` with the same connection string.

## Usage

Every command follows the same pattern:

```bash
gator <command> [arguments...]
```

Commands marked **login required** below run as the user saved in `current_user_name`.
Use `register` or `login` first.

## Commands

### Users

| Command | Description |
|---------|-------------|
| `gator register <name>` | Create a new user and log in as them |
| `gator login <name>` | Switch to an existing user |
| `gator users` | List all users, marking the current one |
| `gator reset` | Delete **all** users. Their feeds, follows and posts are removed too. Use this for testing only. |

### Feeds

| Command | Description |
|---------|-------------|
| `gator addfeed <name> <url>` | Add a new feed and follow it automatically (**login required**) |
| `gator feeds` | List every feed in the database |
| `gator follow <url>` | Follow an existing feed (**login required**) |
| `gator following` | List the feeds you follow (**login required**) |
| `gator unfollow <url>` | Stop following a feed (**login required**) |

### Aggregation and reading

| Command | Description |
|---------|-------------|
| `gator agg <interval>` | Fetch feeds on a loop, e.g. `30s`, `1m`, `1h`. Each tick fetches the feed that was updated longest ago. Stop it with `Ctrl+C`. |
| `gator browse [limit]` | Show the newest posts from your followed feeds (default: 2) (**login required**) |

> Choose a sensible interval for `agg`, such as `1m` or longer, so you don't overload the servers that host the feeds.

## Example Workflow

```bash
# 1. Create a user (this also logs you in)
gator register alice

# 2. Add a couple of feeds
gator addfeed "Hacker News" https://news.ycombinator.com/rss
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml

# 3. Start collecting posts (leave this running in its own terminal)
gator agg 1m

# 4. In another terminal, read the latest posts
gator browse 5

# 5. Manage what you follow
gator following
gator unfollow https://news.ycombinator.com/rss
```

## Project Structure

```
.
├── main.go              # Entry point: loads config, opens the DB, registers commands
├── commands.go          # Command registry and dispatcher
├── middleware.go        # middlewareLoggedIn: loads the current user for protected commands
├── handler_user.go      # register, login, users, reset
├── handler_feed.go      # addfeed, feeds, and feed scraping
├── handler_follow.go    # follow, following, unfollow
├── handler_agg.go       # agg: the periodic fetch loop
├── handler_browse.go    # browse
├── rss_feed.go          # Fetching and parsing RSS XML
├── internal/
│   ├── config/          # Reads and writes ~/.gatorconfig.json
│   └── database/        # Code generated by sqlc
├── sql/
│   ├── schema/          # Goose migrations
│   └── queries/         # SQL queries for sqlc
└── sqlc.yaml            # sqlc configuration
```

## Development

Clone the repo and run the CLI straight from source:

```bash
git clone https://github.com/danl1k3/blog_gator.git
cd blog_gator
go run . <command> [args...]
```

The database access code in `internal/database` is generated by [sqlc](https://sqlc.dev/).
After you change anything in `sql/queries` or `sql/schema`, regenerate it:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```
