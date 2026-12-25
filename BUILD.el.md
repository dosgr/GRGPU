## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

**CPU · GPU — WebGPU · GPU — WebGL2**

Πειραματική προέκδοση για έμπιστες ιδιωτικές ομάδες. Ανυπόγραφα εκτελέσιμα. Χωρίς πλήρη ανεξάρτητο έλεγχο. Παραμένει η προειδοποίηση GO-2024-3218. Εκκρεμούν WebGL2 σε φυσική GPU μέσω Internet, άλλοι προσαρμογείς, RDP και μακροχρόνια σταθερότητα. Υποστηρίζεται μόνο ο ενσωματωμένος υπολογισμός Mandelbrot.

Client Windows x64 δοκιμασμένος από τον δημιουργό. Client και Station Linux x64 ελεγμένα αυτόματα σε loopback. Windows ARM64, Linux ARM64 και δύο macOS clients μόνο μεταγλώττιση. Αυτόνομα Station εκτός Linux x64 μόνο μεταγλώττιση. Η εγκατάσταση Windows χρησιμοποίησε το ενσωματωμένο Bundle.

Δοκιμασμένο commit εφαρμογής [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Οι αλλαγές δημοσίευσης αφορούν μόνο τεκμηρίωση, πακέτα και υποδομή GitHub.



Το απομακρυσμένο WebGL2 υποστηρίζει επαληθευμένα τμήματα. Το Info.Engine δηλώνει μηχανή σε ανάθεση και απάντηση. Η άδεια both αφορά CPU και WebGPU. Για WebGL2 δώσε webgl2 ή all. Ίδια έκδοση στα δύο άκρα. Βλ. οδηγό για τρέχουσα συμπεριφορά. Ακολουθούν ιστορικές σημειώσεις.

# GRGPU ∞ · BUILD

Μετά το sh build.sh εκτέλεσε σε Linux x64.
```sh
sh stations.sh
python3 tests/station.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/meet.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/swarm.py dist/linux-amd64/grgpu
sha256sum -c BINARY-SHA256.txt
```


Go 1.27.5, κέλυφος POSIX και Python 3.10+. Περιλαμβάνεται το vendor. Εκτέλεσε στη ρίζα. Σύγκρινε τα εκτελέσιμα με BINARY-SHA256.txt. Οι χρονικές σημάνσεις των πακέτων μπορεί να διαφέρουν. Για γραφικές δοκιμές χρειάζονται Playwright και απομονωμένο Chrome, για idle.py το psutil.

```sh
export CGO_ENABLED=0 GOPROXY=off
go test -mod=vendor -trimpath .
go vet -mod=vendor ./...
sh build.sh
python3 tests/join.py dist/linux-amd64/grgpu
python3 tests/permissions.py dist/linux-amd64/grgpu
python3 tests/mesh.py dist/linux-amd64/grgpu
```

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)

Μετά τα δύο scripts μεταγλώττισης, εκτέλεσε στο tag έκδοσης με πλήρες ιστορικό και νέο φάκελο εξόδου. Το patch καλύπτει τις αλλαγές από alpha.4 και το bundle διατηρεί τον δοκιμασμένο γονέα. Σύγκρινε τα εκτελέσιμα ανεξάρτητα από μεταδεδομένα αρχείων. Τα PRETEST είναι ιστορικές αναφορές πριν τη δοκιμή του δημιουργού.

    export CGO_ENABLED=0 GOPROXY=off
    python3 release_check.py
    python3 package_release.py ../release
    (cd ../release && sha256sum -c SHA256SUMS.txt)
