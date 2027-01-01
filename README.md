# Hyas

Hyas is a modern database migration tool for PostgreSQL that uses [Starlark](https://bazel.build/rules/starlark) (a Python dialect) for configuration. It allows you to define your desired database schema in code and automatically generates and applies the necessary SQL to sync your database state.

## Features

- **Declarative Schema**: Define your tables, columns, indexes, and foreign keys in Starlark.
- **Introspection**: Automatically detect the current state of your PostgreSQL database.
- **Smart Diffing**: Generates precise SQL migration scripts to reach the desired state.
- **Cross-Platform**: Binaries available for Linux and macOS (amd64 and arm64).
- **Automation-Friendly**: Designed to be used in CI/CD pipelines.

## Installation

### From Source

Ensure you have Go 1.27.5+ installed:

```bash
git clone https://github.com/icosillion/hyas
cd hyas
make build
# Binary will be in bin/hyas
```

### From GitHub Releases

Download the pre-compiled binary for your platform from the [Releases](https://github.com/icosillion/hyas/releases) page.

### GitHub Action

You can install Hyas in your GitHub Actions workflows using the official action:

```yaml
- name: Install Hyas
  uses: icosillion/hyas@v1
  with:
    version: 'latest' # Optional: Specify a version, defaults to latest
    token: ${{ secrets.GITHUB_TOKEN }} # Optional: Use for private repositories
```

> [!IMPORTANT]
> When using this action in a private repository to access another private repository (e.g., calling this action from another repo in your organization), you must ensure the "hyas" repository allows access from other repositories in the organization.
> 
> Go to **Settings > Actions > General** and under **Access**, select **"Allow access to repositories in the [Organization] organization"**.
> 
> If the repositories are in different organizations, you must provide a Personal Access Token (PAT) with `contents: read` scope to the `token` input.

## Configuration

Hyas requires a PostgreSQL connection string provided via the `--dsn` flag or the `HYAS_DSN` environment variable (`--dsn` takes precedence if both are set):

```bash
export HYAS_DSN="postgres://user:password@localhost:5432/dbname?sslmode=disable"
# or
hyas plan --dsn "postgres://user:password@localhost:5432/dbname?sslmode=disable"
```

## Usage

### 1. Define Migrations

Create `.star` files in the current directory (or use `-m` to specify a custom directory).

**Example: `users.star`**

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

### 2. Plan Changes

See what changes Hyas would apply to your database:

```bash
hyas plan
```

### 3. Apply Changes

Execute the generated SQL to sync the database:

```bash
hyas apply
```

### 4. Generate Configuration

Generate Starlark configuration from an existing database:

```bash
# Print to stdout
hyas generate

# Write to individual files in a directory
hyas generate --dir migrations/
```

## Starlark API

### Global Types and Constants

- **Types**: `uuid`, `timestamp`, `text`, `varchar(n)`
- **Actions**: `CASCADE`, `NO_ACTION`, `SET_NULL`, `RESTRICT`, `SET_DEFAULT`
- **Schemas**: `schema.public`

### Functions

- `table(name, schema, columns, primary_key, foreign_keys, indices)`: Defines a table.
- `column(name, nullable, type, default)`: Defines a column.
- `primary_key(columns)`: Defines a primary key.
- `foreign_key(name, columns, ref_columns, on_update, on_delete)`: Defines a foreign key.
- `index(name, columns, unique)`: Defines an index.
- `sql(expression)`: Wraps a raw SQL expression for default values.

### Dynamic Attribute Access

You can refer to columns using `column.name` (e.g., `column.id`) and tables using `table.name` (e.g., `table.users.column.id`) for better readability and validation in `primary_key` and `foreign_key` definitions.
