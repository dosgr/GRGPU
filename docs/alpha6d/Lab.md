# GRGPU ∞ · Laboratory QA / Εργαστηριακός έλεγχος

## English

These Linux measurements are separate from the [two Windows jobs](GRGPU-alpha6d-Field-Verification.md). The pre-release suite recorded 36 jobs, 456 verified blocks, 448 relayed and 8 loopback. Standard and race runs each passed 63 tests and skipped TestDialOrderPrefersLoopbackOnSameHost because the environment had no suitable IPv4 address. Software graphics (SwiftShader) cannot attest physical acceleration. The Core and Station rebuilt byte-for-byte on Linux for both target systems with Go 1.27.5.

A separate [15-session experiment](Evidence/lab.csv) used disposable 6b Genesis processes and unmodified 6d Linux clients. The one session ending on a common relay passed. With different relays, pairing passed 3/5 immediately and 3/3 after 5 s via local TCP forwarders, and 0/3 immediately and 2/3 after 5 s without forwarders. All six failures were HTTP 400 at meet before work. Five explicitly reported ROUTE. The first response body was unavailable. The 9 connected sessions verified all 18 CPU jobs and 144 blocks with credits, including duplicate-request and conflicting-input checks. A delay is not a proven fix. No production failover was performed. No public gateway deployment is part of 6d.

The historical swarm test initially counted both phases of a resumed job. The updated test confirmed one recovered block and 31 fresh blocks, 32 unique verified offsets and the reference digest. No Core changes were made.

## Ελληνικά

Οι μετρήσεις Linux διαχωρίζονται από τις [δύο εργασίες Windows](GRGPU-alpha6d-Field-Verification.md). Στην αρχική σουίτα καταγράφηκαν 36 εργασίες και 456 επαληθευμένα τμήματα, 448 μέσω relay και 8 μέσω loopback. Τόσο ο κανονικός έλεγχος όσο και ο έλεγχος race πέρασαν 63 δοκιμές και παρέλειψαν την TestDialOrderPrefersLoopbackOnSameHost λόγω έλλειψης κατάλληλης IPv4. Το SwiftShader είναι λογισμικό και δεν πιστοποιεί φυσική επιτάχυνση. Η αναμεταγλώττιση Core και Station σε Linux με Go 1.27.5 έδωσε πανομοιότυπα αρχεία για τα δύο λειτουργικά.

Σε [χωριστό πείραμα 15 συνεδριών](Evidence/lab.csv) χρησιμοποιήθηκαν προσωρινοί Genesis 6b και αμετάβλητοι Linux clients 6d. Η μία συνεδρία που κατέληξε σε κοινό relay πέτυχε. Με διαφορετικούς relay, μέσω τοπικών προωθητών TCP το pairing πέτυχε 3/5 άμεσα και 3/3 με αναμονή 5 s. Χωρίς προωθητές πέτυχε 0/3 άμεσα και 2/3 με αναμονή 5 s. Οι έξι αποτυχίες έδωσαν HTTP 400 στο meet πριν την ανάθεση. Οι πέντε ανέφεραν ROUTE. Το σώμα της πρώτης απάντησης δεν ήταν διαθέσιμο. Οι 9 συνδεδεμένες συνεδρίες επαλήθευσαν 18 εργασίες CPU και 144 τμήματα με credits, επανάληψη ίδιου αιτήματος και απόρριψη αντικρουόμενων δεδομένων. Η αναμονή δεν αποτελεί αποδεδειγμένη διόρθωση. Δεν έγινε παραγωγικό failover ή εγκατάσταση δημόσιας πύλης.

Η παλιά δοκιμή swarm μετρούσε μαζί τα δύο στάδια της ίδιας εργασίας. Η ενημερωμένη δοκιμή επιβεβαίωσε ένα ανακτημένο και 31 νέα τμήματα, 32 μοναδικές θέσεις verified και το αναμενόμενο SHA256. Ο Core παρέμεινε αμετάβλητος.
