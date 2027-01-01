# Architecture

```mermaid
flowchart LR
 A[Android Java client] <-->|Pinned TLS WebSocket /v1| B[Go desktop agent]
 E[Local web editor] --> B
 B --> D[Local action dispatcher]
 D --> W[Windows helpers or Linux tools]
 D --> O[Local OBS]
 C[Browser extension] <-->|Native messaging| W
```

The shared HTML/CSS/JavaScript interface is embedded in the Go agent and packaged into Android assets. Native Android code handles camera scanning, Keystore, WebSocket and lifecycle. The agent runs in the logged-in user session. The QR invitation contains DD1, IPv4, port, certificate fingerprint and a one-time secret. The client verifies the fingerprint before sending credentials. Device token hashes are retained on the agent. The mobile client receives sanitized button definitions and sends action IDs and bounded values. Optional free input is a separate permission. The local editor uses a separate session key and Origin validation. Profile revisions and state identifiers are checked. The design is intended for trusted LAN use, not public internet exposure.
