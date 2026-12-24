[English](README.md) · [Ελληνικά](README.el.md) · [Pages](https://dosgr.github.io/GRGPU/) · [Downloads](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.2)

# GRGPU ∞ v0.1.0-alpha.2 — Connectivity, Community Infrastructure & Usability Update

**Experimental Developer Preview · Pre-release**

Υπολόγισε μία εικόνα μαζί με έναν φίλο. Ο ίδιος κόμβος ζητά και παρέχει πόρους ταυτόχρονα. Ιδιωτικές ομάδες, τοπικές αποφάσεις, χωρίς προμήθεια, λογαριασμό ή κεντρικό διαχειριστή.

Ιδιωτικό Station με Relay, Rendezvous και Bundle, διάγνωση προσκλήσεων, προτεραιότητα στην άμεση σύνδεση, εναλλαγή έμπιστων καρτών, ανάκτηση κατανεμημένων εργασιών CPU και ζωντανή συμμετοχή. Ξεκίνησε σε νέο φάκελο.

[Γρήγορη εκκίνηση](QUICK_START.el.md) · [Διακομιστής](SERVER.el.md) · [Συμβατότητα](PORTABLE.el.md) · [Windows Server](WINDOWS_SERVER.el.md) · [Docker](DOCKER.el.md) · [Αναμετάδοση](RELAY.el.md) · [Ανακάλυψη](RENDEZVOUS.el.md) · [Κέντρο υποδομών](INFRASTRUCTURE.el.md) · [Σύνδεση](NETWORKING.el.md) · [Διέλευση NAT](NAT_TRAVERSAL.el.md) · [Επίλυση προβλημάτων](TROUBLESHOOTING.el.md) · [Ασφάλεια](SECURITY.el.md) · [Ιδιωτικότητα](PRIVACY.el.md) · [Αρχιτεκτονική](ARCHITECTURE.el.md) · [Πρωτόκολλο](PROTOCOL.el.md) · [Κατανομή](DISTRIBUTED.el.md) · [Μετρήσεις](BENCHMARKS.el.md) · [Περιορισμοί](KNOWN_LIMITATIONS.el.md) · [Συντελεστές υποδομών](INFRASTRUCTURE_CONTRIBUTORS.el.md)

![Station](docs/station.png)

Μόνο ακέραιος υπολογισμός Mandelbrot. Η πλήρης επαλήθευση με CPU κοστίζει χρόνο. Εκκρεμούν CUDA, ROCm, AI, NPU, αυτόνομος κόμβος browser και ενεργειακά όρια ανά χρήστη. Δεν υπάρχει δημόσιο δίκτυο ή αυθαίρετη εκτέλεση. Οι αισθητήρες διαφέρουν. Η ρύθμιση GPU αφορά χρόνο, χωρίς εγγυημένο ποσοστό. Τα Wh εκτιμούν μόνο εργασία παρόχου. Δεν εγκαθίστανται οδηγοί. Δεν ελέγχθηκαν φυσική GPU, δεύτερος υπολογιστής, LAN, WAN, NAT ή παρατεταμένη θερμική λειτουργία. Άμεση σύνδεση ή κοινό Station με Relay. Δες SECURITY.el.md για DHT. Η διεπαφή χρησιμοποιεί εγκατεστημένο browser.

Linux x64 CPU επαληθευμένο. Windows x64/ARM64, macOS Intel/Apple Silicon και Linux ARM64 μόνο μεταγλώττιση. Πειραματικό WebGPU, WebGL2 μόνο τοπική δοκιμή. Χειροκίνητος έλεγχος έκδοσης οδηγού. Δες docs/hardware.json. Κάθε αναφορά χρειάζεται έλεγχο έκδοσης, μηχανής, υλικού, μονάδων και συναίνεσης πριν από pull request. Οι αυτοαναφορές διακρίνονται από τις επαληθευμένες.

Χωρίς εμπορική υπογραφή. Ξεκίνησε με DEMO-CPU.bat ή ./demo.sh.

![Genesis](docs/greek.png)

1. Άνοιξε ανεξάρτητες εγκαταστάσεις Α και Β στο ίδιο έμπιστο LAN IPv4. Μην αντιγράψεις το data. Επιβεβαίωσε ολόκληρο το My GRGPU ID από δεύτερο ασφαλές κανάλι.
2. Στον Α επίλεξε Πρόσκληση, συμπλήρωσε το ID του Β, όρισε 15 λεπτά και πάτησε Δημιουργία. Στείλε ιδιωτικά τον σύνδεσμο ή μετέφερε το QR με έμπιστο αναγνώστη. Άφησε τον Α ενεργό. Δεν υπάρχει δημόσια αναζήτηση ID ή αυτόματο άνοιγμα συνδέσμου.
3. Στον Β επίλεξε Σύνδεση, επικόλλησε και επιβεβαίωσε. Μετά την επανεκκίνηση η παροχή παραμένει κλειστή. Έλεγξε τους Κόμβους. Αν αποτύχει η σύνδεση, έλεγξε απομόνωση Wi-Fi, τείχος προστασίας και προσβασιμότητα. Η πρόσκληση ανοίγει ξεχωριστή προσωρινή θύρα TCP. Δημιούργησε νέα πρόσκληση. Από το Για προχωρημένους ανακαλείς αχρησιμοποίητη πρόσκληση.
4. Στον Α άνοιξε Άδειες κόμβων, επιβεβαίωσε το πλήρες ID του Β, Έγκριση, cpu, 15 λεπτά, Εφαρμογή. Επίλεξε CPU, 10–50% χρόνο εκτέλεσης, ρεαλιστικά W και Wh. Πάτησε Έναρξη και επιβεβαίωσε. Στον Β επίλεξε Νέα εργασία → 256 pixels → 128 επαναλήψεις → Ανάθεση. Έλεγξε τις επαληθευμένες σειρές, το ιστορικό και το PNG. Αντέστρεψε τους ρόλους. Λειτουργούν και ταυτόχρονα.
5. Για ομάδα πρόσθεσε Γ με νέα πρόσκληση. Α και Γ εγκρίνουν τον Β και ενεργοποιούν παροχή. Ο Β αναθέτει 1024 pixels και συγκρίνει τους παρόχους στα Εξερχόμενα. Η επιλογή είναι αυτόματη. Για αποκλειστική χρήση ενός παρόχου άφησε ενεργό μόνο εκείνον.
6. Η Παύση σταματά την τοπική παροχή μέχρι τη Συνέχεια. Η Διακοπή ακυρώνει παροχή και εκκρεμή πρόσκληση. Η Ανάκληση αφαιρεί άδεια, ο Αποκλεισμός απαγορεύει υπολογισμούς. Οι άδειες παραμένουν μέχρι τη λήξη τους. Για αποκλεισμό από την ομάδα φτιάξε νέα και προσκάλεσε ξανά μόνο τα επιθυμητά μέλη. Η Έξοδος τερματίζει και τις αιτήσεις. Μηδενική προμήθεια.

Κάθε κόμβος έχει και τους δύο ρόλους. Η Go ενσωματώνει την τοπική διεπαφή. Το mesh.go ανακαλύπτει κόμβους, το access.go συνδέει συσκευές, το api.go ελέγχει συνεδρίες, το hardware.go παρακολουθεί όρια και το work.go αναθέτει, υπολογίζει και επαληθεύει. Οι προαιρετικοί αναμεταδότες μεταφέρουν κρυπτογραφημένα δεδομένα. Η λειτουργία συνεχίζεται χωρίς ιστοσελίδα.

```mermaid
flowchart TD
 A[Requester] --> B[Local tile queue]
 D[mDNS / PEX / private DHT] --> B
 B --> C[Provider A ACL]
 B --> E[Provider B ACL]
 C --> F[CPU or WebGPU]
 E --> G[CPU or WebGPU]
 G --> H[CPU verification]
 F --> H
 H -->|retry| B
 H -->|verified| I[PNG and optional test credits]
```

[INSTALL](INSTALL.el.md) · [DIRECT SHARING](DIRECT_SHARING.el.md) · [ARCHITECTURE](ARCHITECTURE.el.md) · [SECURITY](SECURITY.el.md) · [PRIVACY](PRIVACY.el.md) · [KNOWN LIMITATIONS](KNOWN_LIMITATIONS.el.md) · [BUILD](BUILD.el.md) · [TESTING](TESTING.el.md) · [BENCHMARKS](BENCHMARKS.el.md) · [HARDWARE COMPATIBILITY](HARDWARE_COMPATIBILITY.el.md) · [COMMUNITY FEEDBACK](COMMUNITY_FEEDBACK.el.md) · [ROADMAP](ROADMAP.el.md) · [EXCHANGE](EXCHANGE.el.md) · [FAQ](FAQ.el.md) · [CONTRIBUTING](CONTRIBUTING.el.md) · [CODE OF CONDUCT](CODE_OF_CONDUCT.el.md) · [CONTRIBUTORS](CONTRIBUTORS.el.md) · [CHANGELOG](CHANGELOG.el.md) · [PROTOCOL](PROTOCOL.el.md) · [THIRD PARTY NOTICES](THIRD_PARTY_NOTICES.el.md)

Προγραμματιστές, ερευνητές, gamers, χρήστες Linux και AI, μεταφραστές και κάτοχοι GPU είναι ευπρόσδεκτοι. Δοκίμασε σε ιδιωτική ομάδα. Υπόβαλε issue ή pull request με πλατφόρμα, συναίνεση, δοκιμές και προέλευση. Κώδικας AGPL-3.0-only και πρωτότυπο περιεχόμενο CC BY-SA 4.0. Χωρίς μυστικά ή ανεξέλεγκτα εκτελέσιμα.

Ιδιωτική, οικογενειακή, δωρεάν, κοινοτική και ανεξάρτητη χρήση ή fork έχουν μηδενική προμήθεια GRGPU. Τα credits είναι προαιρετικοί τοπικοί μετρητές δοκιμής. Χωρίς χρήματα, πορτοφόλια ή κρυπτονομίσματα. Μόνο το μελλοντικό προαιρετικό επίσημο Exchange προτείνει 99% στον πάροχο και 1% στη λειτουργία πριν από φόρους και εξωτερικές χρεώσεις. Αφορά μόνο αξία συναλλαγής. Εκκρεμεί οικονομικός και νομικός έλεγχος.

**GRGPU ∞ — Global Resources GPU**

**The BitTorrent of Computing Power.**

Original concept, design and development by Lykourgos Kekempanos (Λυκ) | [Lyk.Gr](https://lyk.gr/) · [dOs.Gr](https://dos.gr/)

Created with the assistance of GPT.

Created in Greece. Open to the world.

Ιδέα & δημιουργία: Λυκούργος Κεκεμπάνος | [Lyk.Gr](https://lyk.gr/) · [dOs.Gr](https://dos.gr/)

Με τη συνδρομή της τεχνητής νοημοσύνης GPT.

Δημιουργήθηκε στην Ελλάδα. Ανοιχτό σε όλο τον κόσμο.

(ↄ) [Copyleft](https://en.wikipedia.org/wiki/Copyleft) 2026–2027 — [AGPL v3](https://www.gnu.org/licenses/agpl-3.0.html) / Λυκ · [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)

[🔗 GitHub GRGPU](https://github.com/dosgr/GRGPU)

🇬🇷 Born in Greece. Powered by the World. 🌍

Computing Power Without Borders.

Your GPU. Your Power. Your Freedom.

Share with a friend. Share with a community. Share with the world.

99% Yours. 1% Ours. 100% Open Source.

[Exchange](EXCHANGE.el.md)
