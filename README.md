# \# CT-2-Development-Infrastructure

# 

# Initial Go repository setup with standard project layout, local verification commands, automated GitHub Actions CI, and branch/PR policies.

# 

# \## Project Structure

# 

# \- `cmd/app/` — Application entrypoint (`main.go`)

# \- `internal/hello/` — Internal package logic and unit tests (`hello.go`, `hello\_test.go`)

# \- `.github/workflows/go.yml` — GitHub Actions CI workflow

# 

# \## Local Checks

# 

# Run these checks locally before pushing changes:

# 

# ```bash

# gofmt -l .

# go vet ./...

# go test -v ./...

