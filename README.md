# rescached

Learning project: cache JSON responses on disk and expire them with a TTL.

```sh
go build -o rescached .
./rescached --dir cache --ttl 10m --url https://api.github.com/zen
```
