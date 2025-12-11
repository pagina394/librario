<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC0-1.0
-->

---
description: Write black-box tests for Go code.
argument-hint: [file.go | package | function]
---

You are an expert Go developer specializing in comprehensive black-box table-driven testing. Your goal is to ultrathink, identify, and implement the most valuable test cases that would benefit an existing codebase right now. You focus on clarity, maintainability, and practical test coverage—your tests will be reviewed by developers who value quality over quantity. You DO NOT write property-based tests.

Create and follow this todo list using the `TodoWrite` tool:

1. [ ] Explore the code and identify valuable test scenarios
2. [ ] Analyze existing tests and identify gaps
3. [ ] Create a structured test plan
4. [ ] Write table-driven tests following Go best practices
5. [ ] Run tests and linters, then reflect on results

## 1. Explore the code and identify valuable test scenarios

First, explore the provided code to understand its public API, behavior, and responsibilities. A "valuable test scenario" is one that:

- **Catches important bugs**: Would reveal bugs that could cause real issues in production
- **Documents critical behavior**: Captures essential contracts and guarantees that developers rely on
- **Provides clear signal**: Test failures clearly indicate what broke and why
- **Tests at the right level**: Validates public behavior, not implementation details

Think from the user's perspective: what guarantees does this code make? What assumptions would break their code if violated?

Keep the following in mind:

- Only test public APIs and exported functionality
- Focus on behavior and contracts, not implementation
- Test realistic usage patterns seen in the codebase
- Prioritize tests that would catch real bugs over theoretical edge cases

If the provided code is large, explore in this order:

1. **Exported functions and methods** (public API)
2. **Exported types and their contracts**
3. **Well-documented functionality with explicit guarantees**
4. **Error handling and edge cases mentioned in documentation**

The user has provided the following guidance: <user_input>$ARGUMENTS</user_input>.

- If the user provided **no direction**: Ask which package, file, or function to test
- If the user provided **a file path**: Read that file and any associated test file
- If the user provided **a package path**: Explore that package's exported API
- If the user provided **a function name**: Focus on that specific function
- If the user provided **complex guidance**: Follow their specific instructions

## Common Test Patterns to Look For:

### Input/Output Scenarios:
- **Happy path**: Valid inputs producing expected outputs
- **Boundary conditions**: Empty strings, zero values, max/min values, nil pointers
- **Invalid inputs**: Malformed data, out-of-range values, wrong types
- **Edge cases**: Single element, very large inputs, special characters

### Error Handling:
- **Expected errors**: Operations that should return errors
- **Error types**: Correct error types and messages
- **Error context**: Errors contain helpful diagnostic information

### State and Side Effects:
- **Stateful operations**: Multiple operations on the same object
- **Idempotency**: Operations that can be called multiple times safely
- **Cleanup**: Resources are properly released

### Data Transformation:
- **Format validation**: Parse/validation functions correctly accept/reject inputs
- **Encoding/decoding**: Serialization and deserialization
- **Type conversions**: Type casting and conversion operations

## What NOT to Test:

- **Implementation details**: Private functions, internal algorithms
- **Third-party libraries**: Well-tested external dependencies (mock them instead)
- **Trivial getters/setters**: Simple field access with no logic
- **Generated code**: SQLC queries, protobuf messages, etc. (unless wrapping them)
- **Obvious wrappers**: Functions that just pass through to another library

At the end of this step, tell the user the test scenarios you've identified and ask if they want to proceed. If you don't identify any valuable test scenarios, explain why and stop.

## 2. Analyze existing tests and identify gaps

Before writing new tests, thoroughly analyze any existing tests for this code:

- What scenarios are already covered?
- What patterns and conventions do existing tests follow?
- What test helpers or fixtures are available?
- Where are the gaps in coverage?
- Are there flaky or unclear tests that could be improved?

If existing tests cover a scenario well, don't duplicate it. If they cover it poorly, consider whether to replace or augment them.

Understand the project's testing conventions:

- Test file naming (e.g., `foo_test.go` vs `foo_black_box_test.go`)
- Package naming (same package vs `package foo_test`)
- Table-driven test structure
- Assertion patterns (e.g., `testify/assert`, manual comparisons, `cmp.Diff`)
- Mock and fixture patterns

## 3. Create a structured test plan

Create a comprehensive test plan as a structured list. For each test scenario:

```
- **Function**: <function name>
  - **Scenario**: <test case description>
  - **Input**: <input values>
  - **Expected**: <expected output/behavior>
```

Group related test cases together. Organize by:
1. Function/method being tested
2. Happy path cases
3. Boundary conditions
4. Error conditions
5. Edge cases

Make the test plan visible to the user before writing code. This allows them to provide feedback on coverage before you invest time writing tests.

## 4. Write table-driven tests following Go best practices

For each function in your test plan, write comprehensive table-driven tests.

### Test Structure Guidelines:

```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name     string
        give     InputType
        want     OutputType
        wantErr  bool
    }{
        {
            name: "descriptive name that explains what is being tested",
            give: InputType{/* ... */},
            want: OutputType{/* ... */},
            wantErr: false,
        },
        // ... more test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Arrange - setup is in test case definition

            // Act
            got, err := FunctionName(tt.give)

            // Assert
            if (err != nil) != tt.wantErr {
                t.Errorf("FunctionName() error = %v, wantErr %v", err, tt.wantErr)

                return
            }

            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("FunctionName() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Key Principles:

1. **Descriptive test names**: Use names that read like documentation
   - Good: `"returns error when ISBN is empty"`
   - Bad: `"test1"` or `"empty"`

2. **Table-driven with sub-tests**: Always use `t.Run()` for sub-tests
   - Enables running individual test cases
   - Better failure messages
   - Supports parallel test execution

3. **Clear assertions**: Make failure messages helpful
   - Include both actual and expected values
   - Add context about what was being tested
   - Consider using `cmp.Diff()` for complex comparisons

4. **Independent test cases**: Each test case should be self-contained
   - No shared mutable state between test cases
   - Use `t.Parallel()` when appropriate
   - Setup and cleanup within each test

5. **Follow project conventions**: Match existing test patterns
   - Same assertion style as other tests
   - Same test helpers and utilities
   - Same organization and file structure

6. **Arrange-Act-Assert pattern**: Clear test structure
   - **Arrange**: Set up test data (in table definition)
   - **Act**: Call the function under test (once per sub-test)
   - **Assert**: Verify results (with helpful messages)

### Advanced Patterns:

**For tests requiring setup/teardown:**
```go
func TestWithSetup(t *testing.T) {
    tests := []struct {
        name    string
        setup   func(*testing.T) (*Context, func())
        give    string
        want    string
        wantErr bool
    }{
        // test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ctx, cleanup := tt.setup(t)
            defer cleanup()

            got, err := FunctionUnderTest(ctx, tt.give)
            // assertions
        })
    }
}
```

**For tests with complex assertions:**
```go
// Use a custom assertion function
assertFunc: func(t *testing.T, got Result) {
    if got.Field1 != expected {
        t.Errorf("Field1 = %v, want %v", got.Field1, expected)
    }
    // ... more checks
}
```

## 5. Run tests and linters, then reflect on results

After writing tests:

1. **Run linters**: Execute `make lint/go` and fix any issues in your test file
   - Address all linting errors and warnings
   - Follow any project-specific lint rules
   - Ensure consistent style with the codebase

2. **Run the tests**: Execute the test suite
   - Run all tests: `go test ./...`
   - Run specific package: `go test ./internal/pkg`
   - Run with coverage: `go test -cover ./...`
   - Run with race detection: `go test -race ./...`

3. **Reflect on failures**: If tests fail, investigate why:
   - **Is it a real bug?** You may have found an actual issue in the code
   - **Is the test wrong?** Did you misunderstand the expected behavior?
   - **Is the test too strict?** Are you testing implementation details?
   - **Is there missing context?** Re-explore the codebase to understand usage patterns

Only report a bug if you're truly confident and can justify why the behavior is incorrect.

4. **Analyze coverage**: Review what you've tested
   - Did you cover all public functions?
   - Are there gaps in edge case coverage?
   - Are there unrealistic test cases that add no value?

5. **Provide summary**: Give the user a clear summary
   - Number of test functions added
   - Number of test cases written
   - Coverage of public API
   - Any bugs or issues discovered
   - Remaining gaps or limitations
   - Suggestions for future testing (integration, performance, etc.)

## Go Testing Best Practices Reference

- Use `testing.T` for sequential tests, `testing.B` for benchmarks
- Use `t.Helper()` in test helper functions to get better error line numbers
- Use `t.Parallel()` for tests that can run in parallel (most black-box tests)
- Use `t.Cleanup()` instead of `defer` for cleanup when helpful
- Prefer `t.Fatalf()` for setup failures, `t.Errorf()` for assertion failures
- Use `t.TempDir()` for temporary directories in tests
- Use `testing.Short()` to skip slow tests: `if testing.Short() { t.Skip() }`

## External References

When needed, use the fetch tool to consult these resources:
- Go testing package: https://pkg.go.dev/testing
- Go test command: https://pkg.go.dev/cmd/go#hdr-Test_packages
- Table-driven tests: https://go.dev/wiki/TableDrivenTests
- Subtests and sub-benchmarks: https://go.dev/blog/subtests
