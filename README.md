# Hyas

Hyas is a declarative database migration tool for PostgreSQL that uses [Starlark](https://bazel.build/rules/starlark) (a Python-like configuration language) to define your desired schema as code. It introspects your live PostgreSQL catalog, computes minimal ordered diffs, and generates or applies the SQL needed to converge your database state.

## Features

- **Declarative Starlark Schema**: Define tables, columns, constraints, indexes, partitions, views, functions, triggers, RLS policies, roles, and grants in deterministic `.star` files.
- **Live Catalog Inspection**: Reads your existing PostgreSQL database directly — no shadow database or local migration history table required.
- **Smart SQL Diffing**: Compares `.star` definitions against live Postgres state and emits ordered DDL, splitting transactional and non-transactional statements automatically.
- **Destructive Change Guardrails**: `hyas apply` labels `+` creates, `~` alters, and `-` drops, warns when destructive changes are present (requiring `yes` to confirm), and refuses non-TTY runs without `--yes` or `--auto-approve`.
- **Single Static Binary**: Written in Go with pre-compiled binaries for Linux and macOS (`amd64` and `arm64`).
- **CI/CD Native**: Built for automation with `--detailed-exitcode`, `--no-color`, `--auto-approve`, and the official `icosillion/hyas@v1` GitHub Action.

## Installation

### From GitHub Releases

Download the pre-compiled binary for your OS and architecture (`linux`/`darwin`, `amd64`/`arm64`) from the [Releases](https://github.com/icosillion/hyas/releases) page.

### From Source

Ensure you have Go 1.27.5+ installed:

```bash
git clone https://github.com/icosillion/hyas
cd hyas
make build
# Binary will be at bin/hyas
```

### GitHub Action

Install Hyas in GitHub Actions workflows using `icosillion/hyas@v1`:

```yaml
- name: Install Hyas
  uses: icosillion/hyas@v1
  with:
    version: 'latest' # Optional: release tag to install (defaults to 'latest')
```

## Quickstart

### 1. Configure your PostgreSQL DSN

Set `HYAS_DSN` in your environment or pass `--dsn` to any command (`--dsn` takes precedence if both are set):

```bash
export HYAS_DSN="postgres://user:password@localhost:5432/dbname?sslmode=disable"
```

### 2. Define or generate your schema

Bootstrap `.star` files from an existing database:

```bash
hyas generate --dir migrations/
```

Or create a `.star` file (for example, `migrations/users.star`):

```python
table(
    name = "users",
    schema = schema.public,
    columns = [
        column(
            name = "id",
            nullable = False,
            default = sql("uuid_generate_v7()"),
            type = uuid,
        ),
        column(
            name = "email",
            nullable = False,
            type = varchar(255),
        ),
        column(
            name = "created_at",
            nullable = False,
            type = timestamp,
            default = sql("now()"),
        ),
    ],
    primary_key = primary_key(
        columns = [column.id],
    ),
    indices = [
        index(
            name = "idx_users_email",
            columns = ["email"],
            unique = True,
        ),
    ],
)
```

### 3. Plan & apply changes

```bash
# Preview the diff and generated SQL without modifying the database
hyas plan -m migrations/

# Apply changes (prompts for confirmation; destructive drops require typing 'yes')
hyas apply -m migrations/
```

## CLI Reference

### Global Flags & Environment

| Flag / Env | Default | Description |
| --- | --- | --- |
| `-m, --migrations-dir` | `.` | Directory containing `*.star` migration files. |
| `--dsn` | `""` | PostgreSQL connection string (overrides `HYAS_DSN`). |
| `HYAS_DSN` | `""` | Environment variable fallback for the PostgreSQL connection string. |
| `--no-color` | `false` | Disable ANSI colors and terminal styling (ideal for CI logs). |

### Commands

#### `hyas plan`

Loads `*.star` files from `--migrations-dir`, introspects the target database, and prints detected changes (`+` create, `~` alter, `-` drop), a summary, and the generated SQL. If neither `--dsn` nor `HYAS_DSN` is set in interactive mode, Hyas warns and compares against an empty database state.

- `--detailed-exitcode`: Return exit code `2` when changes are detected (`0` = no changes, `1` = error, `2` = changes).

```bash
hyas plan -m migrations/ --detailed-exitcode --no-color
```

#### `hyas apply`

Computes the diff, prints the change list and summary, and executes the migration statements. Prompts `[y/N]` for non-destructive plans or requires typing `yes` when destructive (`DROP`) changes are present. Refuses to run in non-interactive (no-TTY) environments unless `--yes` or `--auto-approve` is passed.

- `-y, --yes`: Skip the interactive confirmation prompt.
- `--auto-approve`: Alias for `--yes` for non-interactive CI/CD runs.

```bash
hyas apply -m migrations/ --auto-approve
```

#### `hyas generate`

Connects to the database and exports its current schema as Starlark. Prints to `stdout` by default, or writes per-table `<table_name>.star` files plus `schema.star` for non-table objects when `--dir` is provided (skipping existing files unless `--force` is set).

- `-d, --dir`: Directory to write generated `.star` files into.
- `-f, --force` / `--overwrite`: Overwrite existing `.star` files instead of skipping them.

```bash
hyas generate --dir migrations/ --force
```

#### `hyas version`

Prints the Hyas binary version.

## GitHub Actions CI/CD

### Action Inputs

| Input | Required | Default | Description |
| --- | --- | --- | --- |
| `version` | No | `latest` | Release tag to install (e.g., `latest` or `v1.0.0`). |

### Pull Request Plan Workflow

Store your PostgreSQL connection string in **Settings > Secrets and variables > Actions** as `DATABASE_URL` and preview diffs on pull requests:

```yaml
# .github/workflows/hyas-plan.yml
name: Hyas Plan

on:
  pull_request:
    paths:
      - 'migrations/**'

jobs:
  plan:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Install Hyas
        uses: icosillion/hyas@v1
        with:
          version: 'latest'

      - name: Preview schema diff
        env:
          HYAS_DSN: ${{ secrets.DATABASE_URL }}
        run: |
          hyas plan -m migrations/ --no-color
```

### Auto-Apply on Merge Workflow

Use `concurrency` to prevent concurrent DDL runs and `--auto-approve` for non-interactive runners:

```yaml
# .github/workflows/hyas-apply.yml
name: Hyas Apply

on:
  push:
    branches:
      - main
    paths:
      - 'migrations/**'

concurrency:
  group: hyas-production-migrate
  cancel-in-progress: false

jobs:
  migrate:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Install Hyas
        uses: icosillion/hyas@v1
        with:
          version: 'latest'

      - name: Apply schema changes
        env:
          HYAS_DSN: ${{ secrets.DATABASE_URL }}
        run: |
          hyas apply -m migrations/ --auto-approve --no-color
```

## Starlark Schema API

- **Tables & Constraints**: `table()`, `column()`, `primary_key()`, `foreign_key()`, `unique()`, `check()`, `exclude()`, `index()`, `partition_by()`, `partition_of()`
- **Types, Schemas & Extensions**: `schema.public`, `schema()`, `extension()`, `enum()`, `composite_type()`, `composite_attribute()`, `range_type()`, `domain()`, `sequence()`
- **Views, Logic & Security**: `view()`, `materialized_view()`, `function()`, `procedure()`, `arg()`, `trigger()`, `policy()`, `role()`, `grant()`, `default_privilege()`, `comment()`
- **Column Types & Helpers**: `uuid`, `timestamp`, `text`, `varchar(n)`, `char(n)`, `numeric(p, s)`, `decimal(p, s)`, `bit(n)`, `varbit(n)`, `array()`, `sql()`
- **Referential Actions**: `CASCADE`, `NO_ACTION`, `SET_NULL`, `RESTRICT`, `SET_DEFAULT`
- **Dynamic Attribute Access**: Reference columns via `column.id` and cross-table columns via `table.users.column.id` in `primary_key` and `foreign_key` definitions.
