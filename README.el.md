## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

Ιδιωτική δοκιμή με αποκλειστική βάση τη v0.1.0-alpha.4 (9851dfb). Χωρίς δημόσια έκδοση.

- Χωριστός browser worker ανά ενεργοποίηση με έλεγχο τμήματος, γενιά ενεργοποίησης, heartbeat 4 s, άμεση ειδοποίηση εργασίας, περιορισμένα διαγνωστικά και ρητή επανεκκίνηση.
- Παροχή CPU, WebGPU και WebGL2, ανεξάρτητες άδειες, φίλτρα ανάθεσης, επαλήθευση CPU και μικτή κατανομή. Χωρίς αυτόματη αλλαγή σε λογισμικό. Η προϋπάρχουσα άδεια both δεν περιλαμβάνει WebGL2.
- Χωριστές αιτίες για απώλεια συσκευής ή περιβάλλοντος και σφάλμα τοπικής επικοινωνίας. Η απόκρυψη δεν καλεί Παύση. Αφαίρεση διευθύνσεων Station από εξαγωγές του Test Center.
- Windows x64 μόνο μεταγλώττιση. Εκκρεμούν φυσική GPU, RDP και Internet. Διάβασε πρώτα [οδηγό δοκιμών και αποτελέσματα](PRETEST.el.txt). Οι παλαιότερες πληροφορίες και εικόνες που ακολουθούν είναι ιστορικές.

---

[English](README.md) · [Ελληνικά](README.el.md) · [Pages](https://dosgr.github.io/GRGPU/) · [Downloads](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.4)

# GRGPU ∞ v0.1.0-alpha.4 — Simplified Connectivity

**Experimental Developer Preview · Pre-release**

Υπολόγισε μία εικόνα μαζί με έναν φίλο. Ο ίδιος κόμβος ζητά και παρέχει πόρους ταυτόχρονα. Ιδιωτικές ομάδες, τοπικές αποφάσεις, χωρίς προμήθεια, λογαριασμό ή κεντρικό διαχειριστή.

Η Alpha 4 κρατά τους ιδιωτικούς ρόλους Station και απλουστεύει τη σύνδεση σε ID και προσωρινό κωδικό. Ο client βρίσκει την τοπική κάρτα Station, μπορεί να ξεκινήσει ιδιωτική υποδομή από τη διεπαφή και βάζει τα στοιχεία υποδομής μέσα στον κωδικό. Προηγείται η άμεση διαδρομή. Ξεκίνησε σε νέο φάκελο. Οι δημοσιευμένες λήψεις είναι η v0.1.0-alpha.4.

Ο ιδιοκτήτης συνέδεσε δύο υπολογιστές Windows μέσω Internet. Ο υπολογιστής Α έτρεχε Windows 10 σε AMD Ryzen 7 1700X. Ο υπολογιστής Β έτρεχε Windows 11 σε VirtualBox πάνω σε απομακρυσμένο διακομιστή Linux. Πέτυχαν η σύνδεση Internet, το Relay, η αμφίδρομη παροχή CPU, οι απομακρυσμένες εργασίες, η επαλήθευση αποτελεσμάτων, η επιστροφή PNG και οι άδειες παροχής. Και οι δύο κατευθύνσεις ολοκλήρωσαν 16/16 τμήματα, περίπου 8,6 τμήματα/δευτερόλεπτο, σε περίπου 1,86 δευτερόλεπτα. Στην GT 730 η παροχή WebGPU μπήκε αυτόματα σε παύση και η διεπαφή έγραψε «Σε παύση · WEBGPU manual». Δες [Περιορισμούς](KNOWN_LIMITATIONS.el.md).

[Γρήγορη εκκίνηση](QUICK_START.el.md) · [Διακομιστής](SERVER.el.md) · [Συμβατότητα](PORTABLE.el.md) · [Windows Server](WINDOWS_SERVER.el.md) · [Docker](DOCKER.el.md) · [Αναμετάδοση](RELAY.el.md) · [Ανακάλυψη](RENDEZVOUS.el.md) · [Κέντρο υποδομών](INFRASTRUCTURE.el.md) · [Σύνδεση](NETWORKING.el.md) · [Διέλευση NAT](NAT_TRAVERSAL.el.md) · [Επίλυση προβλημάτων](TROUBLESHOOTING.el.md) · [Ασφάλεια](SECURITY.el.md) · [Ιδιωτικότητα](PRIVACY.el.md) · [Αρχιτεκτονική](ARCHITECTURE.el.md) · [Πρωτόκολλο](PROTOCOL.el.md) · [Κατανομή](DISTRIBUTED.el.md) · [Μετρήσεις](BENCHMARKS.el.md) · [Περιορισμοί](KNOWN_LIMITATIONS.el.md) · [Συντελεστές υποδομών](INFRASTRUCTURE_CONTRIBUTORS.el.md)

![Station](docs/station.png)

Μόνο ακέραιος υπολογισμός Mandelbrot. Η πλήρης επαλήθευση με CPU κοστίζει χρόνο. Εκκρεμούν CUDA, ROCm, AI, NPU, αυτόνομος κόμβος browser και ενεργειακά όρια ανά χρήστη. Δεν υπάρχει δημόσιο δίκτυο ή αυθαίρετη εκτέλεση. Οι αισθητήρες διαφέρουν. Η ρύθμιση GPU αφορά χρόνο, χωρίς εγγυημένο ποσοστό. Τα Wh εκτιμούν μόνο εργασία παρόχου. Δεν εγκαθίστανται οδηγοί. Αυτό το περιβάλλον δημοσίευσης δεν έτρεξε δεύτερο φυσικό υπολογιστή. Η δοκιμή Internet του ιδιοκτήτη καταγράφεται παραπάνω. Δες SECURITY.el.md για DHT. Η διεπαφή χρησιμοποιεί εγκατεστημένο browser.

Linux x64 CPU επαληθευμένο εδώ. Ο ιδιοκτήτης επαλήθευσε παροχή CPU σε Windows 10 και Windows 11 μέσω Internet. Windows ARM64, macOS Intel/Apple Silicon και Linux ARM64 μόνο μεταγλώττιση. Πειραματικό WebGPU. Στη δοκιμασμένη GT 730 η παροχή WebGPU μπήκε αυτόματα σε παύση. WebGL2 μόνο τοπική δοκιμή. Χειροκίνητος έλεγχος έκδοσης οδηγού. Δες docs/hardware.json. Κάθε αναφορά χρειάζεται έλεγχο έκδοσης, μηχανής, υλικού, μονάδων και συναίνεσης πριν από pull request. Οι αυτοαναφορές διακρίνονται από τις επαληθευμένες.

Χωρίς εμπορική υπογραφή. Ξεκίνησε με DEMO-CPU.bat ή ./demo.sh.

![Genesis](docs/greek.png)

1. Εξήγαγε τον client σε νέο προσωπικό φάκελο. Άνοιξε START.bat στα Windows ή ./start.sh σε Unix. Η κύρια οθόνη δείχνει το GRGPU ID σου. Η παροχή μένει κλειστή. Μην αντιγράψεις τον φάκελο data σε άλλον υπολογιστή.
2. Στον υπολογιστή που μπορεί να φιλοξενήσει, ή σε οποιονδήποτε όταν υπάρχει ήδη προσβάσιμο Station, επίλεξε Κωδικός σύνδεσης → Δημιουργία. Αντίγραψε χωριστά το ID και τον κωδικό και στείλε τα ιδιωτικά. Το κουμπί Αντιγραφή βάζει και ετικέτες στο πρόχειρο. Το πεδίο κωδικού της Σύνδεσης δέχεται τον ίδιο τον κωδικό. Για πρώτη σύνδεση χρειάζεται ο πλήρης κωδικός. Ο σύντομος κωδικός δουλεύει αφού και οι δύο υπολογιστές φτάνουν το ίδιο Station.
3. Στον άλλο υπολογιστή επίλεξε Σύνδεση, βάλε το ID και τον κωδικό και πάτα Σύνδεση. Περίμενε έως 30 δευτερόλεπτα. Το GRGPU δοκιμάζει πρώτα LAN και άμεση διαδρομή, μετά Relay. Και οι δύο υπολογιστές πρέπει να τρέχουν Alpha 4. Αν τα Windows ζητήσουν άδεια δικτύου, η επιλογή μένει σε σένα.
4. Όταν και οι δύο βλέπουν τον κόμβο, έγκρινε το πλήρες ID στις Άδειες κόμβων και πάτα Έναρξη μόνο αν θέλεις να μοιραστείς υπολογισμό. Ο κωδικός σύνδεσης δεν δίνει άδεια παροχής. Δώσε άδεια CPU, όρισε όρια, ανάθεσε εργασία και έλεγξε τις επαληθευμένες σειρές και το PNG. Αντέστρεψε την άδεια για δοκιμή προς την άλλη κατεύθυνση.
5. Για ομάδα σύνδεσε κάθε επιπλέον υπολογιστή με δικό του ID και κωδικό και έγκρινε τον αιτούντα. Ο αιτών διαλέγει αυτόματα τους διαθέσιμους παρόχους.
6. Η Παύση σταματά την τοπική παροχή μέχρι τη Συνέχεια. Η Διακοπή ακυρώνει την παροχή. Η Ανάκληση αφαιρεί άδεια. Ο Αποκλεισμός απαγορεύει υπολογισμούς. Οι άδειες παραμένουν μέχρι τη λήξη τους. Η Έξοδος τερματίζει και τους δύο ρόλους. Σταμάτησε χωριστά το Station αν το άνοιξες. Ποτέ μη δημοσιεύεις ID, κωδικούς, κάρτες ή συνδέσμους συνεδρίας. Μηδενική προμήθεια.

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
