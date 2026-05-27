# v8_cache_cleaner

[![Build](https://github.com/azheval/v8_cache_cleaner/actions/workflows/build.yml/badge.svg)](https://github.com/azheval/v8_cache_cleaner/actions/workflows/build.yml)

`v8_cache_cleaner` is a cross-platform Go application with a web UI for inspecting and clearing local 1C:Enterprise 8 cache directories.

The UI includes a shared header, an overview page, a dedicated page for registered infobases, and a dedicated page for orphaned cache entries.

![img_01.png](/docs/img/img_01.png)

## Features

- reads registered infobases from `ibases.v8i`
- shows infobase IDs, connection strings, discovered cache paths, and cache size
- shows the total cache size across all discovered cache folders
- highlights cache directories that exist without a matching registered infobase
- supports search across table fields such as name, path, connection string, and ID
- supports client-side sorting by name, ID, path, update date, and cache size
- allows cache cleanup from the web interface

## Data sources

- infobases list: `UserConfigDir()/1C/1CEStart/ibases.v8i`
- cache folders: `UserCacheDir()/1C/1Cv8` and `UserCacheDir()/1C/1Cv82`

On Windows, this usually maps to `%APPDATA%\1C\1CEStart\ibases.v8i` and `%LOCALAPPDATA%\1C\1Cv8`.

## Local run

```bash
go run ./cmd/v8_cache_cleaner
```

The server listens on `http://localhost:8080` by default.

To change the bind address:

```bash
set ADDR=:9090
go run ./cmd/v8_cache_cleaner
```

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).
