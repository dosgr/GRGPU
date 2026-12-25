[Οδηγός](MANUAL.el.md) · [Εγκατάσταση](INSTALL.el.md) · [Relay](DIRECT_SHARING.el.md) · [Αντιμετώπιση](TROUBLESHOOTING.el.md) · [Ασφάλεια](SECURITY.el.md) · [Μετρήσεις](BENCHMARKS.el.md) · [Στόχοι](ROADMAP.el.md) · [Συμμετοχή](CONTRIBUTING.el.md)

Client Windows x64 δοκιμασμένος από τον δημιουργό. Client και Station Linux x64 ελεγμένα αυτόματα σε loopback. Windows ARM64, Linux ARM64 και δύο macOS clients μόνο μεταγλώττιση. Αυτόνομα Station εκτός Linux x64 μόνο μεταγλώττιση. Η εγκατάσταση Windows χρησιμοποίησε το ενσωματωμένο Bundle.

# GRGPU ∞ · SERVER

Ένα εκτελέσιμο, τρεις ρόλοι. Το Station ανοίγει δίγλωσσο τοπικό πίνακα χωρίς ενεργή υποδομή. Μόνο ο πίνακας απαιτεί browser. Σε Unix δώσε δικαίωμα εκτέλεσης. Χωρίς γραφικό περιβάλλον διάλεξε μία ρητή εντολή παρακάτω. Όρισε προσωπικό εγγράψιμο φάκελο. Τερμάτισε με Ctrl+C. Η κάρτα και το station.card είναι μυστικά πρόσβασης έως επτά ημέρες ή μέχρι επανεκκίνηση. Το station.key διατηρεί την ταυτότητα. Επανεκκίνησε πριν λήξει η κάρτα και μοίρασε τη νέα ιδιωτικά. Το κλείσιμο του browser δεν σταματά τη διεργασία.

Προεπιλογές ανά διεργασία 32 συνδέσεις, έως οι μισές σε αναμονή, 24 νέες ανά δευτερόλεπτο, 60 λεπτά ανά ζεύγος, 512 MiB αναμεταδιδόμενων δεδομένων ανά εκκίνηση και 2048 KiB/s ανά κατεύθυνση κάθε ζεύγους. Η κίνηση πρωτοκόλλου προστίθεται. Ρυθμίσεις -limit, -minutes, -mib και -kib. Η Παύση κλείνει τις συνδέσεις και η Συνέχεια δέχεται νέες. Μηνιαία όρια, ωράριο και αυστηρά όρια CPU/RAM χρειάζονται εξωτερικά εργαλεία. Δεν τροποποιείται ο router ούτε γίνεται δημόσια εγγραφή.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)

```sh
./GRGPU-Station-linux-amd64 -role bundle -dir private -listen 127.0.0.1:7443
./GRGPU-Station-linux-amd64 -role rendezvous -dir private-rv -listen 127.0.0.1:7444
./GRGPU-Station-linux-amd64 -role relay -dir private-relay -listen 127.0.0.1:7445
```

Loopback only · Μόνο τοπικά.

![Station](docs/station.png)
