# GRGPU ∞ · alpha.6a · αναφορά αλλαγών και δοκιμών

Ημερομηνία: 2026-12-26  
Commit του build: `f22c1800900b59c5c318e6863faa93f3d009b38e`  
Έκδοση: `0.1.0-alpha.6a`  
Πρωτόκολλο: `0.6a`

Οι μελέτες Agent Ecosystem, Compute Donation, Corporate Participation, Sponsors & Supporters, Web Client και Web Widget διατηρήθηκαν. Το Master Architecture και το Roadmap ενημερώθηκαν. Δεν ξεκίνησε υλοποίηση αυτών των υποσυστημάτων.

Δεν έγινε push, release, δημοσίευση Zenodo ή Software Heritage, αγορά domain, εγκατάσταση στους πραγματικούς servers ή αλλαγή firewall. Η δημοσιευμένη alpha.5b και τα προηγούμενα artifacts έμειναν ανέπαφα.

## Αλλαγές

1. Η Διακοπή δοκιμών ανακαλεί τις τοπικές εξουσιοδοτήσεις. Στέλνει διακοπή με το MAC της εξουσιοδότησης στους Test Nodes που απαντούν μέσω Genesis. Διακοπή χωρίς MAC απορρίπτεται. Το dashboard ζητά επιβεβαίωση και δείχνει το αποτέλεσμα. Αν δεν έχει οριστεί Genesis, το αποτέλεσμα λέει ότι δεν στάλθηκε απομακρυσμένη διακοπή.
2. Η ανάκτηση δέχεται επικόλληση, PNG και drag and drop. Το Developer Pairing απορρίπτεται ως Recovery.
3. Η βοήθεια ανοίγει στη γλώσσα του dashboard.
4. Το Developer Pairing γίνεται δεκτό από το dashboard. Το token δεν εμφανίζεται.
5. Το όνομα adapter του browser είναι `name-reported`. Το UI λέει ότι η φυσική GPU δεν έχει επιβεβαιωθεί.
6. Προστέθηκαν regression tests για την απομακρυσμένη διακοπή μέσω Genesis, την απόρριψη μη εξουσιοδοτημένης διακοπής, την απόρριψη pairing ως Recovery, και την αποδοχή `name-reported` χωρίς να θεωρείται επιβεβαιωμένη φυσική GPU.
7. Ο Windows x64 client και το Linux x64 πακέτο υποδομής χτίστηκαν από το ίδιο commit.
8. Γράφτηκε ασφαλής διαδικασία για μελλοντικές δοκιμές Recovery και απομακρυσμένου TestLab.
9. Γράφτηκε διαδικασία για μελλοντικό production registry authority key. Δεν δημιουργήθηκε τέτοιο κλειδί.

Το ενσωματωμένο δημόσιο κλειδί παραμένει:

`214f53a31bd1dc37a1792523d05a1caf105820e683acf9001ef94142ca08421e`

Το ιδιωτικό seed δεν μπήκε στο repository και δεν μπήκε στο πακέτο των servers.

## Δοκιμές που εκτελέστηκαν εδώ

Περιβάλλον: Linux x64. Αυτές δεν είναι δοκιμές Windows, φυσικής GPU ή πραγματικού Internet.

| Έλεγχος | Αποτέλεσμα |
|---|---|
| `go test -mod=vendor -trimpath .` | PASS |
| `go test -mod=vendor -trimpath ./...` | PASS, μαζί με το πακέτο `infra` |
| Απομακρυσμένο TestLab μέσω τοπικού Genesis: ping, απόρριψη shell, απόρριψη διακοπής με λάθος κλειδί, διακοπή από τον controller, αποτυχία ping μετά τη διακοπή | PASS |
| Τοπικό dashboard Linux: βοήθεια στη γλώσσα του dashboard και στις δύο κατευθύνσεις | PASS |
| Εισαγωγή Recovery PNG και drag and drop, ανάκτηση ταυτότητας | PASS |
| Απόρριψη Recovery PNG στο παράθυρο Developer Pairing | PASS |
| Αποδοχή Developer Pairing από PNG, χωρίς εμφάνιση token, με επιβεβαίωση που μένει ορατή | PASS |
| Διακοπή δοκιμών με επιβεβαίωση και αποτέλεσμα | PASS |
| Χωρίς διεύθυνση Genesis, το αποτέλεσμα λέει ότι δεν στάλθηκε απομακρυσμένη διακοπή | PASS |
| Το ίδιο packaged Linux binary: αποδοχή pairing, νέα διατύπωση επιβεβαίωσης διακοπής, βοήθεια στη γλώσσα του dashboard | PASS |
| WebGL2 probe σε αυτό το Linux: SwiftShader, `software`, physical GPU unconfirmed | PASS ως διατύπωση. Δεν είναι δοκιμή φυσικής GPU |
| WebGPU σε αυτό το περιβάλλον | API unavailable |
| Linux binary `-version`, `registry show`, άδειο registry, δημόσιο κλειδί | PASS |
| Τοπικός Genesis από το νέο Linux πακέτο, health `ok`, protocol `0.6a` | PASS |
| Windows exe: PE32+ x86-64, περιέχει έκδοση, πρωτόκολλο και δημόσιο κλειδί | PASS ως έλεγχος αρχείου. Το exe δεν εκτελέστηκε |
| Portable zip περιέχει `START.bat` και `grgpu.exe` | PASS |
| Το Linux tarball δεν περιέχει `registry-authority.seed` | PASS |
| Τα hashes των προηγούμενων πακέτων `alpha6a-genesis-linux` έμειναν ίδια | PASS |

## Εκκρεμείς δοκιμές

| Έλεγχος | Κατάσταση |
|---|---|
| Εκκίνηση του νέου Windows x64 client με `START.bat` | NOT TESTED |
| Κουμπιά, Recovery PNG, pairing και Διακοπή δοκιμών στον Windows client | NOT TESTED σε Windows. Ελέγχθηκαν μόνο στο τοπικό Linux dashboard |
| Φυσική GPU στον υπολογιστή του δημιουργού | NOT TESTED |
| Εγκατάσταση Genesis 01 και Genesis 02 | NOT TESTED. Δεν εγκρίθηκε ακόμη |
| Σύνδεση των δύο Genesis μεταξύ τους μέσω Internet | NOT TESTED |
| Windows Test Node προς Genesis μέσω Internet | NOT TESTED |
| Cursor Cloud προς Test Node μέσω Genesis | NOT TESTED |
| Πραγματική ανάκληση σε απομακρυσμένο Windows Test Node μέσω Internet | NOT TESTED |
| Πραγματική δοκιμή Recovery με το QR του δημιουργού | NOT TESTED. Η τοπική δοκιμή χρησιμοποίησε δοκιμαστική ταυτότητα |

## Πακέτα

Έλεγχος:

```sh
sha256sum -c SHA256SUMS.txt
```

| Αρχείο | SHA256 |
|---|---|
| `GRGPU-alpha6a-windows-amd64-portable.zip` | `24f3156566e4bcfe340d41e43839ca744113bff0a35c6cd149303d84ccc34285` |
| `grgpu-windows-amd64.exe` | `5e5408d8c65d5f0beb8decd258acbf63a1c8fc70e475a1437dca4214c2fc703a` |
| `START.bat` | `90faba4f298807247a203dd399fba823d8194c20312e22af81f27a6eb71f6b4e` |
| `GRGPU-alpha6a-linux-amd64-infra.tar.gz` | `feb6acbc8f0a3e7ff128a920bb7669b057222042758577fda6a198f6d9b64e0f` |
| `grgpu-linux-amd64` | `3882aa635faeb74cd9d69e34fba3554e2b73d1b0ecea12df31d5b7b522a6f96d` |

## Σύνδεσμοι

- [Windows portable zip](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FGRGPU-alpha6a-windows-amd64-portable.zip)
- [Windows exe](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2Fgrgpu-windows-amd64.exe)
- [START.bat](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FSTART.bat)
- [Linux infrastructure tarball](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FGRGPU-alpha6a-linux-amd64-infra.tar.gz)
- [Linux binary](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2Fgrgpu-linux-amd64)
- [SHA256SUMS](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FSHA256SUMS.txt)
- [Ελληνικός οδηγός εγκατάστασης](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FGENESIS_INSTALL.el.md)
- [Αυτή η αναφορά](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FALPHA6A_STABLE.el.md)
- [Master Architecture](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FGRGPU-MASTER-ARCHITECTURE.el.md)
- [Διαδικασία Recovery και TestLab](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FGRGPU-SAFE-RECOVERY-AND-TESTLAB.el.md)
- [Διαδικασία production registry key](https://cursor.com/agents/bc-8653df4a-bd97-46ef-8dc5-5cfe2ecabf70/artifacts?path=%2Fopt%2Fcursor%2Fartifacts%2Falpha6a-stable%2FGRGPU-PRODUCTION-REGISTRY-KEY.el.md)

## Επόμενο βήμα

Μετά τον έλεγχο του νέου Windows client από τον δημιουργό, μπορεί να εγκριθεί η εγκατάσταση των δύο πραγματικών Genesis και οι δοκιμές μέσω Internet. Αυτό το build δεν τις ξεκινά.
