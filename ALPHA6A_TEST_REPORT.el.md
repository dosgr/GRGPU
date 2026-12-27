# GRGPU ∞ · αναφορά δοκιμών alpha.6a

Ημερομηνία: 2026-12-25. Περιβάλλον: Linux x64 cloud workspace.

| Έλεγχος | Αποτέλεσμα | Κατηγορία |
|---|---|---|
| `go test -mod=vendor -trimpath .` | PASS | Δοκιμή λογισμικού, Linux x64 |
| Υπάρχον join regression | PASS | Τοπική δοκιμή λογισμικού |
| Το create δεν επιστρέφει το μυστικό, το QR υπάρχει μόνο πριν την επιβεβαίωση | PASS | Unit και τοπικό API |
| Η απενεργοποίηση της συνεισφοράς απορρίπτεται, το ίδιο chunk μετράται μία φορά | PASS | Unit test |
| TestLab smoke manifest | PASS | Τοπική δοκιμή λογισμικού |
| Browser: σειρά QR, επιλογή εργασίας, υποχρεωτικό 1%, βοήθεια | PASS | Τοπικός browser, Linux |
| Matrix από το dialog | PASS | Τοπικός browser, Linux |
| Φυσική NVIDIA GPU | NOT TESTED | Θέλει το hardware του δημιουργού |
| Εκκίνηση Windows client | NOT TESTED | Μόνο cross-compile |
| Internet διαδρομή ανάμεσα στους δύο Windows υπολογιστές | NOT TESTED | Θέλει τα μηχανήματα του δημιουργού |
| Genesis 01 και 02 στους Linux servers | NOT TESTED | Η εγκατάσταση δεν εγκρίθηκε |
| Σύνδεση Cursor στους test nodes | NOT TESTED | Δεν υπάρχει διαδρομή από αυτό το περιβάλλον |
| Δύο τοπικοί κόμβοι υποδομής, κατάσταση στον client, απόρριψη πρωτοκόλλου | PASS | Τοπική δοκιμή λογισμικού |
| Σύζευξη δοκιμών, ανάκληση, απόρριψη shell, εργαλεία MCP | PASS | Τοπική δοκιμή λογισμικού και stdio |
| Υπογεγραμμένη αναβάθμιση και rollback | PASS | Τοπική δοκιμή λογισμικού |
| Εκκίνηση υπηρεσίας Windows | NOT TESTED | Μόνο cross-compile |
