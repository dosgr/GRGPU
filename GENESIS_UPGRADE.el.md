# GRGPU ∞ · v0.1.0-alpha.6d · GENESIS_UPGRADE

Normal clients bootstrap automatically. No server upgrade, open port or separate Station is needed for the documented relay exercise. Do not deploy example configs into production.

Η σύνδεση των clients γίνεται αυτόματα. Για τη συγκεκριμένη δοκιμή δεν χρειάζεται αναβάθμιση server, άνοιγμα θύρας ή χωριστό Station. Μη χρησιμοποιήσεις παραδείγματα σε παραγωγή.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

# GRGPU ∞ · Οδηγός αναβάθμισης Genesis

Ο οδηγός είναι για τον ιδιοκτήτη. Αυτό το τοπικό build δεν αναβάθμισε, δεν συνδέθηκε και δεν άλλαξε κανέναν πραγματικό διακομιστή Genesis.

Δημόσια ονόματα: **GENESIS 01 ∞** και **GENESIS 02 ∞**.

## Γιατί χρειάζεται αναβάθμιση

Οι clients αυτού του build μπορούν να μεταφέρουν προσκλήσεις μέσω Genesis και να δημοσιεύουν υπογεγραμμένη παρουσία. Ο Genesis alpha.6a αγνοεί αυτές τις νέες λειτουργίες. Η πραγματική σύνδεση client προς client μέσω των εγκατεστημένων κόμβων, και ο δημόσιος κατάλογος σε αυτούς, μένουν κλειστά μέχρι ο ιδιοκτήτης να αναβαθμίσει και τους δύο Genesis.

## Διατήρηση ταυτότητας

1. Σταμάτα μία υπηρεσία Genesis μόνο όταν ο ιδιοκτήτης εγκρίνει την αναβάθμιση.
2. Κράτα το `node.seed` και τον φάκελο δεδομένων. Το node ID πρέπει να μείνει ίδιο.
3. Αντικατέστησε μόνο το εκτελέσιμο με το νέο πακέτο υποδομής Linux AMD64.
4. Ξεκίνα τον κόμβο και επιβεβαίωσε το ίδιο node ID στη τοπική σελίδα υγείας.
5. Επανάλαβε για τον δεύτερο Genesis.
6. Μην ανοίξεις νέες θύρες. Η TCP 7741 μένει η θύρα mesh. Η υγεία μένει στο localhost.

## Τι δεν κάνει αυτό το build

- Δεν δημιουργεί το κλειδί υπογραφής του production registry. Το κλειδί ανάπτυξης δεν είναι κλειδί production.
- Δεν αλλάζει firewall, NAT ή DNS.
- Δεν χαρακτηρίζει την έκδοση σταθερή.
