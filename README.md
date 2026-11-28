# chisq

[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Windows exe](https://img.shields.io/badge/Windows-exe-blue.svg)](../../releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

> Chi-square goodness-of-fit test against a uniform expected distribution.

Part of [**StatLab**](https://github.com/Sakibpedia/stat-lab) — twenty standalone statistical
analysis tools for Windows, each shipped as a native executable with no runtime dependencies.
Author: **S M Nazmuz Sakib** · sakibpedia@gmail.com

## Detailed use cases

1. **Fairness checks** — test whether dice or random assignment is uniform.
2. **Traffic analysis** — see if events are evenly spread across time buckets.
3. **Survey sanity** — detect uneven response counts before weighting.

## Download and run (Windows)

Download `chisq.exe` from the [Releases](../../releases) page, then:

```powershell
Get-Content data.csv | .\chisq.exe
# or
.\chisq.exe -f data.csv
```

The executable is a native Windows binary — no Python, no installer, no DLLs.

## Build from source

```bash
go test ./...
go build -o chisq.exe .
```

## Example output

```text
{
  "statistic": 0.4,
  "df": 4,
  "p_value": 0.98
}
```

## Input format

One count per line, or comma-separated counts. Each entry is a category.

## Visual preview

![chisq preview](docs/preview.png)

## Testing

`main_test.go` covers the core algorithm with deterministic cases. Run `go test ./...`.

## License and contact

MIT © S M Nazmuz Sakib (2026). Questions: sakibpedia@gmail.com.
