# GRGPU ∞ · v0.1.0-alpha.6d · ROADMAP

Next validation priorities are cold pairing across different Genesis nodes, failover during active work, native hardware evidence and mixed-engine verification. No delivery dates are promised.

Προτεραιότητες είναι η αρχική σύνδεση μέσω διαφορετικών Genesis, το failover κατά την εκτέλεση, η πιστοποίηση υλικού και ο έλεγχος μικτών μηχανών. Δεν έχουν οριστεί ημερομηνίες.

Μεταγενέστερη εργασία Core, μόνο καταγεγραμμένη και όχι ξεκινημένη εδώ: αξιοπιστία pairing μεταξύ Genesis, ετοιμότητα relay, αυτόματη ανάκτηση, παραγωγικό failover, επίσημο DNS bootstrap, πύλες TCP, ιδιωτικότητα υποδομής, φυσική επαλήθευση GPU, μεγαλύτερα φορτία GPU, μετρήσεις CPU/GPU, πολλαπλοί πάροχοι και αιτούντες, επαλήθευση credits, προγραμματισμένη δωρεά πόρων, δημόσιο API, Network Explorer, παγκόσμια στατιστικά, εταιρικό dashboard, πύλη browser προς mesh, SDK, widgets, συμπερασμός LLM, φορτία AI, κατανεμημένος επιστημονικός υπολογισμός και κινητή συμβατότητα. Η alpha.6e είναι χωριστή μελλοντική εντολή. Το Core και το Station μένουν αμετάβλητα σε αυτή τη συμπληρωματική ενημέρωση τεκμηρίωσης.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

# GRGPU ∞ · ROADMAP

Τρέχουσα γραμμή: `v0.1.0-alpha.6b`. Ημερομηνία: 2026-12-26. Δεν είναι σταθερή έκδοση.

Η δημοσιευμένη alpha.5b μένει η δημόσια έκδοση. Αυτό το roadmap δεν την αντικαθιστά και δεν ξεκινά νέα δημοσίευση.

## Τώρα

Προτεραιότητα μένει η πραγματική σύνδεση client προς client μέσω των δύο Genesis. Η τοπική σύζευξη station-only μέσω ενός Genesis και ανάμεσα σε δύο Genesis πέρασε σε αυτό το περιβάλλον. Οι εγκατεστημένοι Genesis τρέχουν ακόμη το προηγούμενο εκτελέσιμο, οπότε η πραγματική διαδρομή Internet μένει κλειστή μέχρι να τους αναβαθμίσει ο ιδιοκτήτης.

Υλοποιήθηκαν τοπικά στην alpha.6b και δεν έχουν επιβεβαιωθεί ακόμη στο πραγματικό Internet:

- Genesis relay για σύζευξη πρόσκλησης.
- Δημόσια ονόματα GENESIS 01 ∞ και GENESIS 02 ∞.
- Μερικό Network Explorer και δημόσιος κατάλογος με συγκατάθεση.
- Υποσέλιδο υποστήριξης με τους υπάρχοντες προορισμούς Bitcoin, Revolut και Facebook. Το PayPal μένει απενεργοποιημένο.
- Έναρξη, παύση και διακοπή εθελοντικής δωρεάς, χωριστά από το υποχρεωτικό 1%.

Εγκεκριμένες μελέτες, διατηρημένες και ακόμη μη υλοποιημένες:

- Agent Ecosystem
- Compute Donation
- Corporate Participation
- Sponsors and Supporters
- Web Client
- Web Widget

Βλέπε `GRGPU-MASTER-ARCHITECTURE.el.md`.

## alpha.6a πριν από την εγκατάσταση Genesis

Έγιναν στο τρέχον τοπικό build, με εκκρεμή επανέλεγχο του δημιουργού στα Windows:

- Η Διακοπή δοκιμών ανακαλεί τις τοπικές εξουσιοδοτήσεις και ειδοποιεί τους προσβάσιμους test nodes.
- Εισαγωγή Recovery QR από PNG και drag and drop.
- Η βοήθεια ακολουθεί τη γλώσσα του dashboard.
- Γραφική αποδοχή Developer Pairing.
- Διατύπωση GPU που δεν ισχυρίζεται φυσικό adapter από όνομα browser ή έλεγχο pixel.

Ακόμη απαιτούνται από τον δημιουργό, και δεν έγιναν εδώ:

- Εκτέλεση του νέου Windows x64 client.
- Επιβεβαίωση ή απόρριψη φυσικής GPU στο μηχάνημα του δημιουργού.
- Εγκατάσταση των δύο Linux Genesis.
- Άνοιγμα της TCP 7741 μόνο όταν το αποφασίσει ο δημιουργός.
- Δοκιμή Windows nodes, Genesis και controller μέσω πραγματικού Internet.

## Μετά τις δοκιμές Internet της alpha.6a

Μόνο με νεότερη έγκριση:

1. Προαιρετικό Web Gateway, έπειτα Web Client. Το gateway δεν γίνεται υποχρεωτική κεντρική υπηρεσία.
2. Προαιρετικό Web Widget, με διαμοιρασμό κλειστό μέχρι ρητή συγκατάθεση.
3. Διεπαφές agents που κρατούν την ταυτότητα, το pairing και την απαγόρευση απομακρυσμένου shell.
4. Εταιρική δωρεά και αρχεία χορηγών, χωριστά από την εξουσία υπολογισμού.
5. Production κλειδί registry authority, δημιουργημένο μόνο από τον δημιουργό, αν το δοκιμαστικό authority πρέπει να αντικατασταθεί πριν από ευρύτερη διανομή.

## Ονόματα μεγάλης διάρκειας

| Version | Codename | Objective |
|---|---|---|
| v0.1.0-alpha | Genesis P2P | Decentralized Computing Core |
| v0.2.0-alpha | GPU Swarm | Real GPU Computing |
| v0.3.0-alpha | Connect | Global Internet P2P Connectivity |
| v0.4.0-alpha | Everywhere | Cross-platform Expansion |
| v0.5.0-alpha | Community | Community Computing Networks |
| v0.6.0-alpha | Exchange | Experimental Compute Economy |
| v0.7.0-alpha | Intelligence | Distributed AI & Machine Learning |
| v0.8.0-alpha | Science | Scientific & Research Computing |
| v0.9.0-beta | Global Network | Public Experimental Network |
| v1.0.0 | Genesis Stable | First Stable Release |

Το προϊόν είναι ακόμη στη γραμμή υποδομής alpha.6a. Ο πίνακας είναι η ιστορική ονομασία μεγάλης διάρκειας. Δεν ισχυρίζεται ότι οι επόμενες γραμμές έχουν υλοποιηθεί.

## Προηγούμενη δοκιμή του δημιουργού, για το αρχείο

Δύο υπολογιστές Windows μέσω Internet, ιδιωτικό Station Bundle, Relay E2E, στη δημοσιευμένη γραμμή alpha.5b. Εκείνα τα αποτελέσματα ανήκουν σε εκείνη την εγκατάσταση. Δεν είναι αποτελέσματα αυτού του build alpha.6a.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)
