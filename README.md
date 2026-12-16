# Go API Autotests

[![API Tests](https://github.com/et891/go-api-autotests/actions/workflows/api-tests.yaml/badge.svg)](https://github.com/et891/go-api-autotests/actions/workflows/api-tests.yaml)

API autotest project written in Go for testing HTTP and gRPC interfaces of the test server.

## Features

- HTTP and gRPC API clients
- Test data builders
- Fixtures and shared resources
- Reusable assertions
- Independent test cases
- Parallel test execution
- Test filtering by tags
- Allure Report generation
- Automated execution in GitHub Actions

## Technologies

- Go
- Axiom
- Resty
- gRPC
- Testify
- GoFakeIt
- Allure Report
- GitHub Actions

## Local Setup

The project requires Go `1.25.5` and a running test server: [github.com/et891/api-go-autotests-server](https://github.com/et891/api-go-autotests-server)

Clone the repository and install the dependencies:

```bash
git clone https://github.com/et891/go-api-autotests.git
cd go-api-autotests
go mod download
```

Run all tests:

```bash
go test -count=1 ./...
```

Run tests in parallel:

```bash
go test -count=1 -p=2 -parallel=3 ./...
```

## Running Tests by Tags

Use the `AXIOM_TEST_TAGS_INCLUDE` environment variable to select a group of tests.

macOS and Linux:

```bash
AXIOM_TEST_TAGS_INCLUDE=SMOKE go test -count=1 ./...
```

Windows PowerShell:

```powershell
$env:AXIOM_TEST_TAGS_INCLUDE = "SMOKE"
go test -count=1 ./...
```

Available main tags:

- `SMOKE`
- `REGRESSION`
- `HTTP`
- `GRPC`

## Allure Report

Remove the results from the previous run before executing the tests.

macOS and Linux:

```bash
rm -rf allure-results
ALLURE_RESULTS_DIR="$(pwd)/allure-results" go test -count=1 ./...
allure open ./allure-results
```

Windows PowerShell:

```powershell
Remove-Item -Recurse -Force allure-results -ErrorAction SilentlyContinue
$env:ALLURE_RESULTS_DIR = Join-Path (Get-Location) "allure-results"
go test -count=1 ./...
allure open ./allure-results
```

Published Allure Report:

[Open Allure Report](https://et891.github.io/go-api-autotests/)

## Project Structure

```text
.
├── assertions       # Reusable test assertions
├── builders         # Test data builders
├── clients          # HTTP and gRPC API clients
├── config           # Project configuration
├── fake             # Random test data generation
├── fixtures         # Test fixtures
├── metadata         # Test metadata and tags
├── models           # Request and response models
├── plugins          # Project plugins
├── resources        # Shared test resources
├── tests            # Runners, suites, and test cases
├── transport        # HTTP and gRPC transport
├── config.yaml      # Test environment configuration
└── go.mod           # Go module dependencies
```

## Continuous Integration

Tests are automatically executed in GitHub Actions after every push to the `main` branch.

The workflow can also be started manually with one of the following test tags:

- `SMOKE`
- `REGRESSION`
- `HTTP`
- `GRPC`

After the test execution, GitHub Actions generates an Allure Report and publishes it to GitHub Pages.
