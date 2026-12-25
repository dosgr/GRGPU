[Οδηγός](MANUAL.el.md) · [Εγκατάσταση](INSTALL.el.md) · [Relay](DIRECT_SHARING.el.md) · [Αντιμετώπιση](TROUBLESHOOTING.el.md) · [Ασφάλεια](SECURITY.el.md) · [Μετρήσεις](BENCHMARKS.el.md) · [Στόχοι](ROADMAP.el.md) · [Συμμετοχή](CONTRIBUTING.el.md)

Client Windows x64 δοκιμασμένος από τον δημιουργό. Client και Station Linux x64 ελεγμένα αυτόματα σε loopback. Windows ARM64, Linux ARM64 και δύο macOS clients μόνο μεταγλώττιση. Αυτόνομα Station εκτός Linux x64 μόνο μεταγλώττιση. Η εγκατάσταση Windows χρησιμοποίησε το ενσωματωμένο Bundle.

# GRGPU ∞ · PORTABLE

**Ένα αρχείο, ένας νέος κόμβος.** Κάθε έκδοση περιλαμβάνει Relay, Rendezvous και Server Bundle. Διάλεξε ρόλο στην εκκίνηση. Χωρίς GPU ή λογαριασμό. Χρησιμοποίησε μόνο έμπιστους κόμβους. Ανυπόγραφα εκτελέσιμα. Έλεγξε το SHA256SUMS.txt από έμπιστη πηγή. Σε Unix δώσε chmod +x. Διάβασε τον [οδηγό](SERVER.el.md). Η τοπική ένδειξη σύνδεσης δεν αποδεικνύει εξωτερική πρόσβαση.

| Station | MB | EN / EL |
|---|---:|---|
| [GRGPU-Station-darwin-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-darwin-amd64) | 8.37 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-darwin-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-darwin-arm64) | 7.76 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-freebsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-freebsd-amd64) | 8.13 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-freebsd-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-freebsd-arm64) | 7.54 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-386](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-386) | 7.93 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-amd64) | 8.21 | Tested / Δοκιμή Linux x64 |
| [GRGPU-Station-linux-arm](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-arm) | 8.06 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-arm64) | 7.54 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-mipsle](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-mipsle) | 9.04 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-riscv64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-riscv64) | 7.21 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-netbsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-netbsd-amd64) | 8.09 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-openbsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-openbsd-amd64) | 8.13 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-386.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-windows-386.exe) | 8.15 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-amd64.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-windows-amd64.exe) | 8.44 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-arm64.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-windows-arm64.exe) | 7.65 | Build only / Μόνο μεταγλώττιση |

Ο client δοκιμάστηκε εδώ σε Linux amd64. Ο ιδιοκτήτης δοκίμασε παροχή CPU σε Windows amd64 μέσω Internet. Μεταγλωττίστηκε επίσης για Linux arm64, Windows arm64 και macOS Intel/Apple Silicon. Station με εξαρτήσεις vendor και [Go](https://go.dev/doc/install/source) 1.27.5, GOARM=7 και MIPS little-endian hard float. Έλεγξε δικαιώματα, ιδιωτικό εγγράψιμο φάκελο και αρχιτεκτονική.

| Συσκευή | Κατάσταση και επιλογή |
|---|---|
| Windows Server, VPS, dedicated | Αδοκίμαστη εγκατάσταση. Ταίριαξε λειτουργικό και CPU. Χωρίς οθόνη χρειάζονται παράμετροι. |
| Pi | Πειραματικά Linux armv7 ή arm64. Εκτός ARMv6. |
| Synology / QNAP | Πειραματικά Linux amd64/arm64 με έλεγχο περιορισμών firmware και ACL. |
| OpenWrt | Πειραματικά με ταύτιση ISA, ABI, έλεγχο RAM και flash. Χωρίς softfloat. |
| Docker | Πειραματικό Dockerfile χωρίς δοκιμή εκτέλεσης. |
| Android | Χωρίς έκδοση. Χρειάζεται ορατή υπηρεσία, διαχείριση δικτύου, μπαταρίας, απαιτήσεων καταστήματος και [περιορισμών εκκίνησης](https://developer.android.com/develop/background-work/services/fgs/restrictions-bg-start). |
| iOS / iPadOS | Χωρίς έκδοση. Ο [χρονοπρογραμματισμός](https://developer.apple.com/documentation/backgroundtasks/choosing-background-strategies-for-your-app) δεν εγγυάται συνεχή λειτουργία. Προβλέπεται χειρισμός στο προσκήνιο με υπογραφή, άδεια LAN και έλεγχο App Store. |
| Browser και άλλα συστήματα | Χωρίς αυτόνομο server. Ο browser ελέγχει το τοπικό πρόγραμμα. |


[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)
