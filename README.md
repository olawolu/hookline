# 🪝 Hookline

**Hookline** is a tactical, lightweight CLI tool designed to automate API testing directly from your OpenAPI specifications. No more heavy GUI clients or manual Postman exports—just feed it your spec and your credentials, and let it rip.

## Features

- **Spec-Driven Discovery**: Automatically identifies all endpoints and methods from your OpenAPI (v3) files.
- **Smart Auth Mapping**: Maps your JSON credentials file directly to the `securitySchemes` defined in your spec (supports API Keys, Bearer Tokens, and Basic Auth).
- **Zero Configuration**: Runs immediately without needing to set up "collections" or "environments" manually.
- **Verbose Debugging**: Use the `--verbose` flag to see exact response bodies when tests fail.

## Installation

Ensure you have Go installed, then clone the repository and build:

```bash
git clone https://github.com/olawolu/preview.git
cd preview
go build -o hookline ./cmd/hookline
```

## Usage

Hookline requires an OpenAPI specification file and optionally a credentials JSON file.

### 1. Prepare your Credentials (Optional)
Create a `creds.json` file where the keys match the names of the `securitySchemes` in your OpenAPI spec:

```json
{
  "bearerAuth": "your-jwt-token",
  "apiKeyAuth": "your-api-key"
}
```

### 2. Run the Test
```bash
./hookline --spec openapi.yaml --creds creds.json
```

### Flags
- `-s, --spec`: (Required) Path to the OpenAPI YAML/JSON file.
- `-c, --creds`: Path to the credentials JSON file.
- `-u, --url`: Override the base URL defined in the spec.
- `-v, --verbose`: Show the response body when a request fails (non-2xx status code).

## Why Hookline?

Postman is great for exploration, but it's "heavy" for automated CI checks or quick local verification. Hookline is built for developers who want to stay in the terminal and ensure their implementation matches their documentation.
