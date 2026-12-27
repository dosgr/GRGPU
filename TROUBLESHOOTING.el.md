# GRGPU ∞ · alpha.6d · TROUBLESHOOTING

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

### FAQ and recovery

- Missing provider? Confirm the same group, full ID, unexpired engine grant, active sharing and compatible engine. Leave the picker open for refresh. Never broaden permissions to fix discovery.
- ROUTE during pairing? Check the issuer is online and both relay sessions have settled. Check group membership before issuing a fresh full invitation. A connected relay alone does not guarantee a route to the issuer.
- Job uncertain after disconnect? Check Outgoing on the requester, Incoming on the provider and history by Job ID before attempting anything else. Never submit again blindly.
- WebGPU missing? Check browser support, acceleration, drivers and adapter diagnostics. A CPU run is a separate test. Stop if the computer overheats or becomes unresponsive.
- After both jobs use Export P2P JSON on each PC. Keep originals private. Compare Job, Y, Attempt, Engine, reciprocal Peer, sent/verified Digest, Route, Relay and complete. CHECK-PAIR.html runs locally with two files in Edge or Chrome for the separate two-CPU, credits-on scenario only. See the field report for mixed verification.

### Συχνές ερωτήσεις και ανάκτηση

- Λείπει ο πάροχος; Έλεγξε ομάδα, ID, ισχύ άδειας για τη σωστή μηχανή, ενεργή παροχή και συμβατότητα. Άφησε το παράθυρο επιλογής ανοιχτό για ανανέωση. Μη διευρύνεις τα δικαιώματα.
- ROUTE στο pairing; Έλεγξε ότι ο εκδότης είναι συνδεδεμένος και ότι σταθεροποιήθηκαν οι δύο συνεδρίες relay. Έλεγξε την ομάδα πριν εκδοθεί νέα πλήρης πρόσκληση. Ο ενεργός relay μόνος του δεν εγγυάται διαδρομή προς τον εκδότη.
- Αβέβαιη εργασία μετά από αποσύνδεση; Έλεγξε Εξερχόμενα στον αιτούντα, Εισερχόμενα στον πάροχο και ιστορικό με το ίδιο Job ID. Απόφυγε τυφλή επανυποβολή.
- Λείπει η WebGPU; Έλεγξε browser, επιτάχυνση, οδηγούς και διαγνωστικά προσαρμογέα. Η CPU μετρά ως χωριστή δοκιμή. Σταμάτησε σε υπερθέρμανση ή πάγωμα.
- Μετά τις δύο εργασίες πάτησε Εξαγωγή P2P JSON σε κάθε PC. Φύλαξε ιδιωτικά τα πρωτότυπα. Σύγκρινε Job, Y, Attempt, Engine, αντίστροφα Peer, Digest των sent/verified, Route, Relay και complete. Το CHECK-PAIR.html ανοίγει τοπικά σε Edge ή Chrome με δύο αρχεία για το χωριστό σενάριο δύο CPU εργασιών με credits. Για μικτή δοκιμή δες την αναφορά.
