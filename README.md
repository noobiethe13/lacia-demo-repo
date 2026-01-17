# Lacia Demo Repository

This repository contains intentional bugs in multiple programming languages for testing Lacia's error detection and automatic fixing capabilities.

## Languages

- **Python** - Flask app with division error
- **JavaScript** - Express app with null reference error
- **Go** - HTTP server with nil pointer dereference
- **Java** - Spring-like service with NullPointerException
- **Rust** - HTTP handler with unwrap() panic
- **Dart** - Service with null reference (force unwrap)

## Usage

This repository is used by the Lacia demo mode. The demo injector generates error logs that match the bugs in these files, and the Lacia agent attempts to fix them.

## Bugs

| Language | File | Bug | Expected Fix |
|----------|------|-----|--------------|
| Python | `python/app.py` | Division by zero | Add zero check |
| JavaScript | `javascript/index.js` | Undefined property access | Add null check |
| Go | `go/main.go` | Nil pointer dereference | Add nil check |
| Java | `java/App.java` | NullPointerException | Add null check |
| Rust | `rust/main.rs` | unwrap() on None | Use match or unwrap_or |
| Dart | `dart/main.dart` | Force unwrap (!) on null | Use null-aware operators |
