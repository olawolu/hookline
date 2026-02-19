# Contributing to Hookline

Thank you for your interest in Hookline! As an open-source project, we welcome contributions of all kinds—from bug fixes to new features.

## How to Contribute

### 1. Report Bugs
If you find a bug, please open an issue with:
- Your OpenAPI spec version.
- The command you ran.
- The expected vs. actual behavior.

### 2. Feature Requests
Open an issue to discuss new features before implementation. We aim to keep Hookline lightweight and focused.

### 3. Pull Requests
1. Fork the repository.
2. Create a feature branch (`git checkout -b feature/amazing-feature`).
3. Commit your changes with clear, descriptive messages.
4. Push to the branch.
5. Open a Pull Request.

## Development Setup

Hookline is built with Go. To get started:

```bash
# Install dependencies
go mod download

# Run tests (when implemented)
go test ./...

# Build locally
go build -o hookline ./cmd/hookline
```

## MVP Roadmap
- [ ] Implement dynamic JSON payload generation based on schemas.
- [ ] Add support for OAuth2 flow.
- [ ] Implement response schema validation (Contract Testing).
- [ ] Add concurrency control for faster testing.

## Code of Conduct
Please be respectful and professional in all interactions within the Hookline community.
