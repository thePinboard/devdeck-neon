# Testing and limitations

The original 1.1.0 report dated January 1, 2027 records successful MSI/EXE installation under Wine, QR pairing and fingerprint rejection, action execution, revocation, Linux installation and integration, six Go tests with race detection, 20 Robolectric tests across four Android API levels, UI checks at three resolutions, and a simulated YouTube page test. These are historical reported results, not fresh hardware validation.

Outstanding: physical Windows and Android devices, camera sensor, real Wi-Fi/firewall behavior, live YouTube, OBS, hardware brightness/audio and Wake-on-LAN. Windows go vet reported two pointer-conversion warnings. Robolectric reported resource ID 0 warnings. The native Windows window remains German. See `archive/Pruefung.md` for the full original report.

This GitHub packaging pass verified the four original release SHA-256 hashes and archive integrity. It did not rebuild the application or rerun runtime tests; the available local Go version is 1.23.2, below the required 1.27.5.
