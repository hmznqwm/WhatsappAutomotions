# Security Policy

## Security & Privacy Principles

**WhatsappAutomotions** is designed to run **100% self-hosted** on your own machine or server:
- WhatsApp session credentials are stored locally in `auth_info/session.db` (pure-Go SQLite).
- AI API keys and phone lists are stored in `.env` (excluded by `.gitignore`).
- Conversation audit logs are stored locally in `logs/messages.jsonl`.
- **`READ_ONLY=true`** is enabled by default to prevent unintended outbound replies.

## Reporting a Vulnerability

If you discover a security issue (such as credential leakage, guardrail bypass, or a dependency vulnerability), please report it responsibly via GitHub Security Advisories or contact the repository owner with reproduction steps—without exposing any private keys or phone numbers.
