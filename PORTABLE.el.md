# GRGPU ∞ · PORTABLE

**Ένα αρχείο, ένας νέος κόμβος.** Κάθε έκδοση περιλαμβάνει Relay, Rendezvous και Server Bundle. Διάλεξε ρόλο στην εκκίνηση. Χωρίς GPU ή λογαριασμό. Χρησιμοποίησε μόνο έμπιστους κόμβους. Ανυπόγραφα εκτελέσιμα. Έλεγξε το SHA256SUMS.txt από έμπιστη πηγή. Σε Unix δώσε chmod +x. Διάβασε τον [οδηγό](SERVER.el.md). Η τοπική ένδειξη σύνδεσης δεν αποδεικνύει εξωτερική πρόσβαση.

| Station | MB | EN / EL |
|---|---:|---|
| [GRGPU-Station-darwin-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-darwin-amd64) | 7.17 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-darwin-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-darwin-arm64) | 6.64 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-freebsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-freebsd-amd64) | 6.97 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-freebsd-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-freebsd-arm64) | 6.42 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-386](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-linux-386) | 6.87 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-linux-amd64) | 7.04 | Tested / Δοκιμή Linux x64 |
| [GRGPU-Station-linux-arm](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-linux-arm) | 6.95 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-linux-arm64) | 6.49 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-mipsle](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-linux-mipsle) | 7.80 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-riscv64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-linux-riscv64) | 6.23 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-netbsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-netbsd-amd64) | 6.93 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-openbsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-openbsd-amd64) | 6.97 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-386.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-windows-386.exe) | 7.07 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-amd64.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-windows-amd64.exe) | 7.25 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-arm64.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.2/GRGPU-Station-windows-arm64.exe) | 6.56 | Build only / Μόνο μεταγλώττιση |

Ο client δοκιμάστηκε σε Linux amd64. Μεταγλωττίστηκε επίσης για Linux arm64, Windows amd64/arm64 και macOS Intel/Apple Silicon. Station με βασική βιβλιοθήκη [Go](https://go.dev/doc/install/source) 1.27.5, GOARM=7 και MIPS little-endian hard float. Έλεγξε δικαιώματα, ιδιωτικό εγγράψιμο φάκελο και αρχιτεκτονική.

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
