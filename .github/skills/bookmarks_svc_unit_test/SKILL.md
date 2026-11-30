
---
name: golang-unit-test
description: Generate comprehensive Go unit tests using table-driven tests, mocks, and testify. Use when creating or modifying Go unit tests.
---

# Golang Unit Test Skill

When generating Go unit tests, follow these rules:

1. Use table-driven tests whenever appropriate.
2. Use testify/assert and testify/require.
3. Mock external dependencies.
4. Cover success cases and error cases.
5. Cover edge cases and invalid inputs.
6. Follow Go naming conventions.
7. Do not modify production code unless requested.
8. Run go test ./... after generating tests.
9. Aim for at least 90% code coverage where practical.

## Test Structure

- Arrange: Prepare input and dependencies.
- Act: Execute the function.
- Assert: Verify results.

## Error Handling

Always test:
- Valid input.
- Invalid input.
- Dependency errors.
- Unexpected errors.
