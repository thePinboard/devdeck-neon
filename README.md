<p align="center"><img src="assets/banner.svg" alt="DevDeck Neon" width="100%"></p>

# DevDeck Neon

![Version](https://img.shields.io/badge/version-1.1.0-925cff) ![License](https://img.shields.io/badge/license-MIT-aaff39) ![Android](https://img.shields.io/badge/Android-8%2B-17121f) ![Desktop](https://img.shields.io/badge/desktop-Windows%20%7C%20Linux-925cff)

**Turn your Android phone or tablet into a customizable, local-first desktop control surface.** Built for developers, IT professionals, educators, creators and everyday productivity. No DevDeck account, cloud relay or telemetry is required.

## Features

- Customizable decks, folders, drag-and-drop editor, profiles and contextual switching.
- Hotkeys, application and file launching, URLs, text snippets, bounded macros and locally configured scripts.
- Media controls, volume, compatible display brightness, audio mixer and optional touchpad.
- OBS integration, YouTube browser extension, editing shortcuts for Premiere and Resolve.
- QR pairing, device revocation, multiple computers and hardware-dependent Wake-on-LAN.
- Six themes, including Terminal with violet and neon green; 51 language choices with partial translations outside German and English.

![DevDeck Neon promotional artwork](assets/neon-artwork.png)

*Promotional artwork, not a verified runtime screenshot.*

[![DOWNLOAD DEVDECK NEON](https://img.shields.io/badge/%E2%86%93%20DOWNLOAD-DEVDECK%20NEON-39FF14?style=for-the-badge&labelColor=24103D)](https://github.com/thePinboard/devdeck-neon/releases/tag/v1.1.0)

## Get started

Download the appropriate files from the repository's Releases section once published. Install **one** Windows package (MSI recommended for a fresh installation, or EXE), or use the Linux archive. Install the Android APK, start the desktop agent and pair both devices on the same trusted private network using the one-time QR code. See [installation](docs/INSTALLATION.md) for details.

| Platform | Requirements |
|---|---|
| Android | API 26–37 (Android 8–17), current System WebView |
| Windows | Windows 10/11 x64; .NET Framework 4.8 for advanced media |
| Linux | x86-64 graphical session; X11 recommended for input |

Windows installers are not Authenticode-signed. Verify hashes and investigate security warnings rather than disabling protection. Android uses a local project signing key. Physical-device acceptance testing remains outstanding.

## Documentation

- [Installation and usage](docs/INSTALLATION.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Build from source](docs/Build.md)
- [Testing and limitations](docs/TESTING.md)
- [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [Roadmap](ROADMAP.md)

## Source layout

`agent/` — Go desktop agent and shared web UI; `android/` — Java client; `windows/` — C# helpers and packaging; `browser/` — extension; `linux/` — packaging; `tests/` — integration and Android tests; `licenses/` — retained third-party notices.

[![DOWNLOAD DEVDECK NEON](https://img.shields.io/badge/%E2%86%93%20DOWNLOAD-DEVDECK%20NEON-39FF14?style=for-the-badge&labelColor=24103D)](https://github.com/thePinboard/devdeck-neon/releases/tag/v1.1.0)

## License

MIT for DevDeck's original code. Bundled third-party components retain their own licenses. See [LICENSE](LICENSE) and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

Created by **Daniel Kiebler**.
