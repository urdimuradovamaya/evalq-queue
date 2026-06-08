# evalq-queue

Evaluation jobs pile up quickly when a batch of DNS record checks runs against
a zone. This queue keeps the pending work on disk in priority order so a long
run can be resumed, and it reports how many jobs per second the worker got
through.

## What it does

- `add` reads a cases file and appends every case at one priority level.
- `list` prints pending work, highest priority first, oldest first on ties.
- `run` marks the top N jobs done and records when they finished.
- `report` prints done/pending counts and the observed throughput.
- State lives in `evalq.json` in the working directory unless `--queue` is set.

## Cases file

Each non-empty line is `name = note`; `#` starts a comment.

```
a-record    = resolve the apex A record
mx-priority = verify MX preference ordering
ttl-floor   = check minimum TTL of 300
```

## Usage

```
evalq add cases.ini --prio 5
evalq run --limit 2
evalq report
```

Report output looks like:

```
done=2 pending=1 window=4s throughput=0.5000 jobs/s
```

## Caveats

- The worker is a stub: `run` records completion but executes no check.
- Priorities are flat integers with no aging, so low-priority jobs can starve.
- The queue file is not locked; two writers at once will clobber each other.

## Tests

```
go test ./...
```
