# rescached

A tiny JSON response cache I wrote while learning Go. Requests are keyed by
`sha256(method + " " + url)`, stored on disk as one JSON file per entry, and
dropped once their TTL runs out.

## What it does

- `--ttl` sets the lifetime for new entries; anything at or past the deadline counts as expired.
- Expired entries are skipped on load and removed on the next save, so the directory does not grow forever.
- Bodies are capped at 4 MiB so one bad endpoint cannot fill the disk.
- Entries keep the original status code, so a cached 404 stays a 404.
- `--list` prints key prefix, expiry and URL for a quick look.

## Usage

```sh
git clone https://github.com/epnpa/rescached
go build -o rescached .
./rescached --dir cache --ttl 10m --url https://api.github.com/zen
./rescached --dir cache --ttl 10m --list
```

The second run prints something like:

```
cached https://api.github.com/zen (46 bytes)
entries=1 evicted=0 written=1 dir=cache
```

## Edge cases worth knowing

- A missing key and an expired key are reported differently by the cache package, but the CLI just skips both.
- `--ttl 0` is clamped to one minute instead of disabling expiry.
- Restoring from disk keeps the original expiry, so restarting the process does not refresh anything.

## Tests

```sh
go test ./...
```
