# Contributing to WhatsappAutomotions

Thank you for contributing to **WhatsappAutomotions — BY Hamizan Qowiem**!

## Workflow

1. **Fork** this repository and create a new branch from `main`:
   ```bash
   git checkout -b feat/your-feature-name
   ```
2. Ensure code formatting, static analysis, and tests pass:
   ```bash
   gofmt -w .
   go vet ./...
   go test -v ./...
   ```
3. **Never** include `.env`, `auth_info/`, `logs/`, or any credentials in your commits.
4. Open a **Pull Request** with a clear summary of your changes and test results.

## Code Guidelines
- Follow idiomatic Go conventions (`gofmt`, doc comments on exported symbols).
- Add unit tests (`*_test.go`) for any new guardrail rules, config parsers, or AI responder logic.
