# Testing & CI/CD Guide

## Test Suite Summary

✅ **All tests passing (100%)**
⚡ **Blazing fast performance** (10ns for critical operations)

### Test Coverage

#### Unit Tests (15 test cases)

**Type Tests** (`internal/sleeper/types_test.go`):
- ✅ `TestPlayerWeekStats_GetStat` - Safe stat extraction with nil handling
- ✅ `TestPlayerWeekStats_StatAccessors` - All 7 stat accessor methods
- ✅ `TestPlayerWeekStats_SnapPercentage` - Snap % calculation with edge cases
- ✅ `TestPlayerWeekStats_FullName` - Name concatenation

**Transformer Tests** (`internal/sleeper/transformer_test.go`):
- ✅ `TestConstructGameID` - Game ID construction with alphabetical sorting
- ✅ `TestParseDate` - Date parsing with multiple formats
- ✅ `TestTransformer_Transform` - End-to-end transformation with fixtures
- ✅ `TestTransformer_EmptyDirectory` - Error handling for missing data

#### Benchmarks (4 performance tests)

**Performance Tests** (`internal/sleeper/benchmark_test.go`):
- ⚡ `BenchmarkSnapPercentage` - **10.75 ns/op** (106M ops/sec)
- ⚡ `BenchmarkStatAccessors` - **45.51 ns/op** (27M ops/sec)
- ⚡ `BenchmarkConstructGameID` - **123.3 ns/op** (9.5M ops/sec, 64B/op)
- ⚡ `BenchmarkFullName` - **14.44 ns/op** (83M ops/sec)

### Running Tests

```bash
# Run all tests
go test ./internal/sleeper/...

# Run with verbose output
go test -v ./internal/sleeper/...

# Run with coverage
go test -cover ./internal/sleeper/...

# Run benchmarks
go test -bench=. -benchmem ./internal/sleeper/...

# Run specific test
go test -run TestPlayerWeekStats_SnapPercentage ./internal/sleeper/...
```

---

## CI/CD Integration

### GitHub Actions Workflow

Create `.github/workflows/test.yml`:

```yaml
name: Test

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.22'

      - name: Download dependencies
        run: go mod download

      - name: Run tests
        run: go test -v -race -coverprofile=coverage.out ./...

      - name: Check coverage
        run: |
          go tool cover -func=coverage.out
          COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//')
          echo "Coverage: $COVERAGE%"
          if (( $(echo "$COVERAGE < 70" | bc -l) )); then
            echo "Coverage below 70% threshold"
            exit 1
          fi

      - name: Run benchmarks
        run: go test -bench=. -benchmem ./...

  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.22'

      - name: golangci-lint
        uses: golangci/golangci-lint-action@v3
        with:
          version: latest

  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.22'

      - name: Build
        run: |
          go build -v ./cmd/fetch_sleeper
          go build -v ./cmd/transform_sleeper
          go build -v ./cmd/build_features
```

### Pre-commit Hook

Create `.git/hooks/pre-commit`:

```bash
#!/bin/bash

echo "Running tests..."
go test ./internal/sleeper/... || exit 1

echo "Running go fmt..."
go fmt ./... || exit 1

echo "Running go vet..."
go vet ./... || exit 1

echo "✓ All pre-commit checks passed"
```

Make it executable:
```bash
chmod +x .git/hooks/pre-commit
```

### Makefile for Common Tasks

Create `Makefile`:

```makefile
.PHONY: test bench cover lint build clean

# Run all tests
test:
	go test -v -race ./...

# Run benchmarks
bench:
	go test -bench=. -benchmem ./internal/sleeper/...

# Generate coverage report
cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Run linters
lint:
	golangci-lint run

# Build all binaries
build:
	go build -o bin/fetch_sleeper ./cmd/fetch_sleeper
	go build -o bin/transform_sleeper ./cmd/transform_sleeper
	go build -o bin/build_features ./cmd/build_features

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Install dependencies
deps:
	go mod download
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run all checks (for CI)
ci: lint test bench
```

Usage:
```bash
make test      # Run tests
make bench     # Run benchmarks
make cover     # Generate coverage report
make lint      # Run linters
make build     # Build all binaries
make ci        # Run all CI checks
```

---

## Test-Driven Development Workflow

### 1. Before Making Changes

```bash
# Ensure all tests pass
go test ./...

# Check current coverage
go test -cover ./...
```

### 2. When Adding New Features

1. **Write the test first** (TDD approach):
   ```go
   func TestNewFeature(t *testing.T) {
       // Arrange
       input := setupTestData()

       // Act
       result := NewFeature(input)

       // Assert
       if result != expected {
           t.Errorf("got %v, want %v", result, expected)
       }
   }
   ```

2. **Run the test** (should fail):
   ```bash
   go test -run TestNewFeature
   ```

3. **Implement the feature**

4. **Run the test** (should pass):
   ```bash
   go test -run TestNewFeature
   ```

5. **Run all tests**:
   ```bash
   go test ./...
   ```

### 3. When Fixing Bugs

1. **Write a test that reproduces the bug**
2. **Verify test fails**
3. **Fix the bug**
4. **Verify test passes**
5. **Run full suite**

### 4. Before Committing

```bash
# Run full test suite
make test

# Check coverage
make cover

# Run linters
make lint

# If all pass, commit
git add .
git commit -m "feat: add new feature"
```

---

## Best Practices Implemented

### ✅ Table-Driven Tests
```go
tests := []struct {
    name string
    input int
    want int
}{
    {"case 1", 1, 2},
    {"case 2", 2, 4},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        // test logic
    })
}
```

### ✅ Test Fixtures
- Real data samples in `testdata/`
- Reusable across multiple tests
- Easy to update when API changes

### ✅ Subtests
- Organized with `t.Run()`
- Clear test names
- Individual pass/fail reporting

### ✅ Benchmarks
- Performance regression detection
- Memory allocation tracking
- Useful for optimization

### ✅ Edge Case Coverage
- Nil handling
- Zero values
- Empty inputs
- Invalid data

---

## Coverage Goals

| Package | Target | Current |
|---------|--------|---------|
| `internal/sleeper` | 80% | TBD |
| `internal/models` | 90% | TBD |
| `internal/features` | 85% | TBD |
| `internal/ingest` | 80% | TBD |
| **Overall** | **80%** | **TBD** |

Generate coverage report:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

---

## Continuous Improvement

### Weekly Tasks
- [ ] Review test coverage reports
- [ ] Add tests for any uncovered code paths
- [ ] Update benchmarks if performance changes
- [ ] Review and update test fixtures

### Monthly Tasks
- [ ] Security audit (`go list -m all | nancy sleuth`)
- [ ] Dependency updates (`go get -u ./...`)
- [ ] Performance profiling
- [ ] Documentation updates

### Before Each Release
- [ ] All tests pass
- [ ] Coverage >= 80%
- [ ] Benchmarks show no regressions
- [ ] Documentation up to date
- [ ] CHANGELOG updated
- [ ] Version tagged in git

---

## Troubleshooting

### Tests Fail Locally But Pass in CI
- Check Go version: `go version`
- Ensure dependencies are up to date: `go mod download`
- Check for race conditions: `go test -race`

### Slow Tests
- Run benchmarks to identify bottlenecks
- Use `testing.Short()` to skip slow tests: `go test -short`
- Profile tests: `go test -cpuprofile=cpu.prof`

### Flaky Tests
- Add retry logic for external dependencies
- Use test fixtures instead of live APIs
- Check for race conditions: `go test -race`

---

## Next Steps

See [NEXT_STEPS.md](./NEXT_STEPS.md) for the project roadmap and immediate priorities.
