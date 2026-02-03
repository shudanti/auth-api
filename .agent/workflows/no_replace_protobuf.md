---
description: Rule to prevent local replace directives for protobuf-go
---
# No Replace Directive for protobuf-go

> [!IMPORTANT]
> Do NOT add `replace gitlab.com/wenill/protobuf-go => /home/henry/data/projects/protobuf-go` to `go.mod`.

This directive points to a local directory that may not exist on other machines or in CI/CD environments.
To update `protobuf-go`, always use:
```bash
go get gitlab.com/wenill/protobuf-go@latest
```
