# spark

**spark** watches glob patterns and runs commands on change.

## Usage

### CLI Mode

```bash
spark "**/*.go" "go fmt ./..." "**/*.md" "echo 'Markdown changed'"
```

### Config Mode

```bash
spark
```

Uses `spark.toml` in the current directory:

```toml
[[watches]]
patterns = ["**/*.go", "**/*.md"]
command = "go fmt ./..."

[[watches]]
patterns = ["**/*.yaml"]
command = "echo 'YAML changed'"
```

## Flags

- `-v`, `--verbose`: Show command output