# GRGPU ∞ · αναφορά δοκιμών alpha.6

Ημερομηνία: 2026-12-25. Περιβάλλον: Linux x64 cloud workspace. Δεν είναι το Windows μηχάνημα του δημιουργού.

## Αυτοματοποιημένες

| Έλεγχος | Αποτέλεσμα | Κατηγορία |
|---|---|---|
| `go test -mod=vendor -trimpath .` | PASS | Δοκιμή λογισμικού σε Linux x64 |
| `go vet -mod=vendor .` | PASS | Στατικός έλεγχος |
| Αριθμητική credit quantum και εκκαθάριση `1250 → 870` | PASS | Unit test |
| Recovery payload και απόρριψη λάθος checksum | PASS | Unit test |
| Επαλήθευση εικόνας, ήχου, πινάκων και Monte Carlo, και απόρριψη αλλοίωσης | PASS | Unit test |
| Διπλή δέσμευση 1000 + 1000 από 1250 | PASS, η δεύτερη απορρίφθηκε | Unit test |
| Δοκιμαστικό credit απορρίφθηκε από το πειραματικό ledger | PASS | Unit test |
| Απόδειξη ανακλημένης συσκευής απορρίφθηκε | PASS | Unit test |
| Grant developer έγινε δεκτό και η ανάκληση απορρίφθηκε | PASS | Unit test |
| Αποτυχία chunk ανατέθηκε ξανά και το επαληθευμένο chunk μετρήθηκε μία φορά | PASS | Unit test |
| Πελάτης plaintext απορρίφθηκε από το TLS mesh | PASS | Τοπική δοκιμή λογισμικού |
| Τρία τοπικά TLS relays, χρήστης Α στο relay 1, χρήστης Β στο relay 3, επαληθευμένο Monte Carlo | PASS | Προσομοιωμένο τοπικό δίκτυο, loopback |
| Δύο ταυτόχρονες εργασίες mesh και επανασύνδεση μετά τη διακοπή του relay 1 | PASS | Προσομοιωμένο τοπικό δίκτυο, loopback |

## Τοπικοί έλεγχοι εφαρμογής

| Έλεγχος | Αποτέλεσμα | Κατηγορία |
|---|---|---|
| Τοπικό API: δημιουργία ταυτότητας, επιβεβαίωση, Monte Carlo, image resize και Mandelbrot 128×64 | PASS | Τοπική διεργασία Linux |
| Browser: dashboard, εικόνα Recovery QR, επαληθευμένη εργασία, συνεισφορά, δίγλωσση βοήθεια, πλάτος 360px | PASS | Τοπικός browser σε Linux |

## Τι δεν δηλώνεται

- Δεν δοκιμάστηκε φυσική GPU σε αυτό το περιβάλλον.
- Τα Windows x64 και οι υπόλοιποι στόχοι έγιναν μόνο cross-compile σε αυτό το πέρασμα.
- Δεν επαναλήφθηκε δοκιμή Internet relay ανάμεσα στον υπολογιστή του δημιουργού και το Windows VM.
- Δεν εγκαταστάθηκαν Genesis nodes στους production servers.
- Δοκιμές λογισμικού, mesh σε loopback και cross-compiled binaries δεν είναι αποτελέσματα φυσικού hardware.

## Έλεγχοι που μένουν για τον δημιουργό

Ακολούθησε το `ALPHA6_USER_TESTS.el.md`.
