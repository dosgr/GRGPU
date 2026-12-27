[English](README.md)

# GRGPU ∞ — Global Resources GPU

**GRGPU ∞ — The Torrent of Computing Power.**

[Windows AMD64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/GRGPU-alpha6d-Windows-AMD64.zip) · [Linux AMD64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/GRGPU-alpha6d-Linux-AMD64.tar.gz) · [Source / Κώδικας](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/GRGPU-alpha6d-Source.zip) · [Docs / Οδηγοί](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/GRGPU-alpha6d-Documentation.zip) · [SHA256SUMS](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/SHA256SUMS)

[![Concept DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.25638791.svg)](https://doi.org/10.5281/zenodo.25638791) [![Version DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.25673944.svg)](https://doi.org/10.5281/zenodo.25673944) [![Software Heritage](https://archive.softwareheritage.org/badge/origin/https://github.com/dosgr/GRGPU/)](https://archive.softwareheritage.org/browse/origin/?origin_url=https://github.com/dosgr/GRGPU) [![SWHID](https://archive.softwareheritage.org/badge/swh:1:rev:e295f53daf54ef123a0ad7f16c854ae93fbc4ccf/)](https://archive.softwareheritage.org/swh:1:rev:e295f53daf54ef123a0ad7f16c854ae93fbc4ccf) [![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/dosgr/GRGPU/badge)](https://scorecard.dev/viewer/?uri=github.com/dosgr/GRGPU)

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Ανάπτυξη](DEVELOPERS.el.md) · [FAQ](FAQ.el.md) · [Αλλαγές](CHANGELOG.el.md) · [Στόχοι](ROADMAP.el.md) · [Υποστήριξη](SUPPORT.el.md) · [Χορηγίες](SPONSORSHIP.el.md) · [Κοινότητα](COMMUNITY.el.md) · [Επιστήμη](SCIENTIFIC.el.md) · [Pages](https://dosgr.github.io/GRGPU/)

Παράθεσε το έργο με το Concept DOI [10.5281/zenodo.25638791](https://doi.org/10.5281/zenodo.25638791) και αυτή την προέκδοση με το DOI έκδοσης [10.5281/zenodo.25673944](https://doi.org/10.5281/zenodo.25673944). Αρχειοθετημένη αναθεώρηση: [swh:1:rev:e295f53daf54ef123a0ad7f16c854ae93fbc4ccf](https://archive.softwareheritage.org/swh:1:rev:e295f53daf54ef123a0ad7f16c854ae93fbc4ccf). Έκδοση: [swh:1:rel:b10960e4d2827008445a1a37ab3ceb71690624ee](https://archive.softwareheritage.org/swh:1:rel:b10960e4d2827008445a1a37ab3ceb71690624ee). Νεότερο στιγμιότυπο του main: [swh:1:snp:7485eb9d61accb941b93d56d3a3ef290791615c9](https://archive.softwareheritage.org/swh:1:snp:7485eb9d61accb941b93d56d3a3ef290791615c9). Τα στοιχεία Windows παραπάνω είναι τα ήδη δημοσιευμένα αποτελέσματα πεδίου.

## Ελληνικά

Το GRGPU ∞ είναι αποκεντρωμένο δίκτυο ανοιχτού κώδικα για διαμοιρασμό υπολογιστικής ισχύος CPU και GPU μεταξύ κόμβων. Το επίσημο slogan είναι **GRGPU ∞ — The Torrent of Computing Power.**

**Υλοποιημένα στην v0.1.0-alpha.6d.** Έμπιστες ιδιωτικές ομάδες, ανακάλυψη κόμβων, αναμετάδοση Genesis και επαληθευμένη ανταλλαγή της τρέχουσας πειραματικής εργασίας. Τα τμήματα Mandelbrot είναι αυτή η εργασία επαλήθευσης. Δεν είναι ολόκληρος ο στόχος του έργου.

**Μελλοντική εργασία, που δεν είναι υλοποιημένη σε αυτή την προέκδοση.** Ευρύτερες εργασίες CPU και GPU, ευρύτερο δημόσιο δίκτυο, αμειβόμενη εκτέλεση και πιστοποίηση φυσικού υλικού. Δες το [ROADMAP.el.md](ROADMAP.el.md).

Πειραματική προέκδοση για έμπιστες ιδιωτικές ομάδες. Δύο υπολογιστές Windows αντάλλαξαν επαληθευμένες εργασίες Mandelbrot μέσω GENESIS 01 ∞ με κλειστά δοκιμαστικά credits. Ο Α ζήτησε CPU από τον Β (256 × 256, 128 επαναλήψεις, 8/8 σε 808 ms). Ο Β ζήτησε WebGPU από τον Α (512 × 512, 256 επαναλήψεις, 16/16 σε 2,753 s). Η ανεξάρτητη ανακατασκευή επιβεβαίωσε τα δύο SHA256 των PNG και τα 24 τμήματα. Δεν καταγράφηκε διαφορά ή διπλή ολοκλήρωση.

Τα αρχικά ανυπόγραφα portable πακέτα περιέχουν Core και Station. Έλεγξε το SHA256SUMS πριν την αποσυμπίεση. Εκτέλεσε START-6D.bat ή START-6D.sh. Για τη μικτή δοκιμή ακολούθησε τον [εικονογραφημένο οδηγό](docs/alpha6d/Guide.md) αντί των ιστορικών σημειώσεων των πακέτων. Χρησιμοποίησε πλήρη ιδιωτική πρόσκληση και περιορισμένη άδεια στον σωστό κόμβο.

**Περιορισμοί.** Το pairing μεταξύ διαφορετικών Genesis μπορεί να αποτύχει πριν την ανάθεση. Χρειάζονται περισσότερες δοκιμές παραγωγικού failover. Η WebGPU δεν πιστοποιεί φυσική επιτάχυνση. Δεν προσφέρεται αμειβόμενη εκτέλεση. Τα δημόσια σημεία Genesis είναι ενσωματωμένα. Μην κοινοποιείς προσωπικά JSON, κλειδιά ή προσκλήσεις. Δες την [ασφάλεια](SECURITY.md) και την υφιστάμενη προειδοποίηση GO-2024-3218.

[Δημιουργοί](AUTHORS.md) · [AGPL](LICENSE) · [CC BY-SA](LICENSE-DOCS)
