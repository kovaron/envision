# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in Envision, please report it responsibly.

### How to Report

**DO NOT** create a public GitHub issue for security vulnerabilities.

Instead, please email security concerns to the project maintainers directly or use GitHub's private vulnerability reporting feature if available.

### What to Include

When reporting a vulnerability, please include:

1. Description of the vulnerability
2. Steps to reproduce
3. Potential impact
4. Suggested fix (if any)

### Response Timeline

- **Initial Response**: Within 48 hours
- **Status Update**: Within 7 days
- **Fix Timeline**: Depends on severity, typically within 30 days for critical issues

### Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |

## Security Best Practices

When deploying Envision:

1. **Use HTTPS** - Always deploy behind a TLS-terminating proxy
2. **Secure Credentials** - Store `ENCRYPTION_KEY` and `ADMIN_PASSWORD_HASH` securely
3. **Restrict Access** - Use firewall rules to limit access to the application
4. **Regular Updates** - Keep Envision and dependencies up to date
5. **Database Security** - Protect the SQLite database file with appropriate permissions

## Token Storage

Envision stores API tokens (GitHub, GitLab) encrypted using AES-256-GCM. The encryption key must be:

- Exactly 32 characters
- Stored securely (not in version control)
- Rotated periodically for production deployments
