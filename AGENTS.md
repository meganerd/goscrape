# goscrape - Agent Instructions

## Project Overview
goscrape is a Go CLI tool that scrapes CPU specifications from product listing URLs and displays them in a formatted table.

## Architecture

```
goscrape/
├── main.go          # Entry point, CLI argument parsing, orchestrates workflow
├── fetcher/         # HTTP fetching (simple + browser mode for JS-rendered pages)
├── parser/          # Extracts CPU model names from HTML
├── cpudb/           # CPU specification database
│   ├── epyc.go      # AMD EPYC specs
│   ├── xeon.go      # Intel Xeon specs
│   └── consumers.go # Consumer CPUs (Ryzen, Threadripper, Core, Atom)
├── display/         # Formatted output (table, JSON, CSV)
├── config/          # Configuration file support (~/.goscrape.yaml)
├── interactive/     # Interactive mode prompts
├── MEMORY/          # Work history and project notes
├── Plans/           # Future plans and designs
└── go.mod           # Go module definition
```

## Key Packages

| Package     | Responsibility                              |
|-------------|---------------------------------------------|
| `fetcher`  | Fetch HTML via HTTP or headless Chrome      |
| `parser`    | Extract CPU model names from HTML          |
| `cpudb`     | Lookup CPU specifications                  |
| `display`   | Pretty-print CPU specs (table/JSON/CSV)     |
| `config`    | Configuration file support                 |
| `interactive` | Interactive mode prompts                   |

## Supported CPU Families

| Family       | Examples                              |
|--------------|---------------------------------------|
| AMD EPYC     | EPYC 7551, EPYC 9654, EPYC 7763      |
| Intel Xeon   | Xeon Gold 6148, Xeon Platinum 8280     |
| AMD Ryzen    | Ryzen 5 5600X, Ryzen 9 5950X          |
| AMD Threadripper | Threadripper 3960X, TR Pro 5995WX |
| Intel Core   | i9-12900K, i5-12400, i7-12700K        |
| Intel Atom   | Atom C3758, Atom C3558                 |

## Usage

```bash
# Basic fetch (HTTP only)
go run main.go <url>

# Browser mode (JS-rendered pages)
go run main.go -browser <url>

# Output formats
go run main.go -output json <url>
go run main.go -output csv <url>

# Caching
go run main.go -cache <url>

# Parallel processing (multiple URLs)
go run main.go -parallel url1.txt url2.txt

# Interactive mode
go run main.go -i

# Build and run
go build -o goscrape && ./goscrape <url>
```

## Configuration

goscrape reads configuration from `~/.goscrape.yaml`:

```yaml
defaultUrl: ""
outputFormat: "table"  # table, json, csv
browserMode: false
cacheEnabled: false
cacheDir: "~/.goscrape/cache"
parallel: false
maxParallel: 4
allowedDomains: []
```

## Development Workflow

### Running Tests
```bash
go test ./...
```

### Code Quality
```bash
go fmt ./...
go vet ./...
go mod tidy
```

## Adding New CPU Families

1. **cpudb/consumers.go**: Add specs to the database map
2. **parser/parser.go**: Add extraction regex pattern and function
3. **main.go**: Update `processURL()` to handle the new family
4. **display/table.go**: Ensure table handles new CPU type
5. **AGENTS.md**: Update Supported CPU Families table

## Project Conventions

- All Go files use `go fmt` formatting
- Tests colocated with source files (`*_test.go`)
- Error handling: log warning for missing data, continue processing
- URLs validated before fetching
- CPU models are case-insensitive during extraction
