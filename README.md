# evaldiff-cli

`evaldiff` compares two evaluation run files and flags the cases that got worse. Cases are matched by `id`, so the two runs can carry different ordering or a different case count.

## Quick start

```
go build -o evaldiff .
./evaldiff base.json new.json --threshold 0.02
```

```
status     case        base    new     delta
regressed  math-1042   0.9100  0.8700  -0.0400
improved   code-0031   0.4400  0.5100  +0.0700
added      safety-777  0.0000  0.6200  +0.0000

1 regressed, 1 improved, 1 added, 0 removed (threshold 0.0200)
```

## Flags

| flag | default | meaning |
| --- | --- | --- |
| `--threshold`, `-t` | `0.02` | smallest score delta that counts as a change |
| `--json` | off | emit the report as JSON instead of a table |
| `--fail-on-regression` | off | exit 1 when at least one case regressed |

## Input format

```json
{
  "name": "nightly",
  "cases": [
    {"id": "math-1042", "score": 0.91, "passed": true},
    {"id": "code-0031", "score": 0.44, "passed": false}
  ]
}
```

`name` is optional and falls back to the file path. Duplicate or missing `id` values stop the load with an error.

## Statuses

- `regressed` — passed before, fails now, or the score dropped by at least the threshold
- `improved` — the mirror image of the above
- `unchanged` — inside the threshold band
- `added` / `removed` — the case exists in only one run

## Exit codes

| code | meaning |
| --- | --- |
| `0` | comparison finished |
| `1` | regressions found and `--fail-on-regression` was set |
| `2` | bad arguments or an unreadable run file |

## Tests

```
go test ./...
```
