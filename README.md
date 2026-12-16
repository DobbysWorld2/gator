# Gator

Gator is a command-line RSS feed aggregator written in Go. It stores users, feeds, follows, and posts in PostgreSQL, fetches feeds on a schedule, and lets you browse posts from the feeds you follow in your terminal.

## Prerequisites

You need the following installed to run Gator:

- **Go 1.22 or newer** — <https://go.dev/doc/install>
- **PostgreSQL** — <https://www.postgresql.org/download/>
- **Goose** for running database migrations:
  ```bash
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```

Make sure `$(go env GOPATH)/bin` is on your `PATH` so installed Go tools and the Gator binary can be found.

## Install the Gator CLI

Install the CLI with `go install` from the repository root:

```bash
go install .
```

Because this module is named `blog_aggregator`, `go install .` places an executable named `blog_aggregator` in `$(go env GOPATH)/bin`. If you want the installed command to be named `gator`, build it with that name and move it onto your `PATH`:

```bash
go build -o gator .
mkdir -p "$(go env GOPATH)/bin"
mv gator "$(go env GOPATH)/bin/gator"
```

After this, `gator` (or `blog_aggregator` if you used plain `go install .`) is a standalone, statically compiled binary and does not require the Go toolchain to run. Use `go run .` only during development.

## Set Up PostgreSQL and the Schema

1. Create a database for Gator, for example:

   ```bash
   createdb gator
   ```

2. Create the Gator config file at `~/.gatorconfig.json` with the connection URL for your database. Replace the example values with your own PostgreSQL credentials:

   ```json
   {
     "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
     "current_user_name": ""
   }
   ```

   The `db_url` value must be a valid PostgreSQL connection string. Gator reads this file every time it runs. Commands that change the current user write the updated username back to this file.

3. Apply the database migrations from the repository root:

   ```bash
   goose -dir sql/schema postgres "$DB_URL" up
   ```

   Here `DB_URL` should be the same connection string you put in `~/.gatorconfig.json`. For example:

   ```bash
   export DB_URL="postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
   goose -dir sql/schema postgres "$DB_URL" up
   ```

   The migrations create the `users`, `feeds`, `feed_follows`, and `posts` tables.

## Run Gator

Register a user and start using the program:

```bash
gator register alice
gator addfeed "Hacker News" "https://news.ycombinator.com/rss"
gator feeds
```

If you installed the binary as `blog_aggregator`, use that command name instead of `gator`. During development, run commands with `go run .`:

```bash
go run . register alice
go run . addfeed "Hacker News" "https://news.ycombinator.com/rss"
go run . feeds
```

## Commands

| Command | Description |
| --- | --- |
| `gator register <username>` | Create a user and set them as the current user. |
| `gator login <username>` | Log in as an existing user. |
| `gator reset` | Delete all users (and, through cascading foreign keys, their feeds, follows, and posts). |
| `gator users` | List all registered users. |
| `gator addfeed <name> <url>` | Add a feed and automatically follow it as the current user. |
| `gator feeds` | List all feeds, their URLs, and their creators. |
| `gator follow <url>` | Follow an existing feed by URL. |
| `gator following` | List the feeds the current user follows. |
| `gator unfollow <url>` | Stop following a feed by URL. |
| `gator browse [limit]` | Show posts from followed feeds, newest first. Defaults to 2 posts. |
| `gator agg <duration>` | Continuously fetch feeds and save their posts. |

### Fetching feeds

`agg` runs until you stop it with `Ctrl+C`. It fetches the least recently fetched feed every time the ticker fires, saves new posts to the database, and ignores posts whose URL already exists. The duration argument uses Go duration syntax, such as `1s`, `1m`, or `1h`. For example:

```bash
gator agg 1m
```

Leave that running in one terminal while you use other Gator commands in another. Start with a conservative interval so you do not overwhelm the feed servers.

Because `agg` is a long-running loop, use `Ctrl+C` to stop it when you are finished.
