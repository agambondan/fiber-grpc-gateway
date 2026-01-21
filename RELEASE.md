# Release Guide

## Go Install

Tag a release and let users install:

```bash
go install github.com/agambondan/fiber-grpc-gateway/cmd/fgwgen@<tag>
```

## .deb Package

```bash
make deb VERSION=<version>
```

The package is produced in `dist/` with filename `fgwgen_<version>_<arch>.deb`.

## Metadata

- Control file: `scripts/build_deb.sh`
- Maintainer scripts: `packaging/deb/postinst`, `packaging/deb/prerm`
