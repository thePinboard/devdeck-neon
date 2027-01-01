# Security policy

## Supported version

Report issues against the latest published release (currently packaged as 1.1.0). No guaranteed patch SLA is offered.

## Reporting

Use GitHub private vulnerability reporting if enabled by the maintainer. Otherwise request a private contact channel without posting exploit details publicly. Include affected version, platform, impact and minimal reproduction. Redact tokens, pairing QR codes, editor URLs, passwords and personal paths.

## Deployment

Use trusted private networks only. Never expose ports 8765 or 8766 to the internet. Run the agent without administrator privileges. Revoke lost devices and review optional input permissions. Protect local configuration and certificates; the optional OBS password is stored in plaintext in local configuration. Only import trusted profiles. Verify release hashes. No independent security audit is claimed.
