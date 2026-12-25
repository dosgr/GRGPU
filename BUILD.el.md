## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

Ιδιωτική δοκιμή με αποκλειστική βάση τη v0.1.0-alpha.4 (9851dfb). Χωρίς δημόσια έκδοση.

- Χωριστός browser worker ανά ενεργοποίηση με έλεγχο τμήματος, γενιά ενεργοποίησης, heartbeat 4 s, άμεση ειδοποίηση εργασίας, περιορισμένα διαγνωστικά και ρητή επανεκκίνηση.
- Παροχή CPU, WebGPU και WebGL2, ανεξάρτητες άδειες, φίλτρα ανάθεσης, επαλήθευση CPU και μικτή κατανομή. Χωρίς αυτόματη αλλαγή σε λογισμικό. Η προϋπάρχουσα άδεια both δεν περιλαμβάνει WebGL2.
- Χωριστές αιτίες για απώλεια συσκευής ή περιβάλλοντος και σφάλμα τοπικής επικοινωνίας. Η απόκρυψη δεν καλεί Παύση. Αφαίρεση διευθύνσεων Station από εξαγωγές του Test Center.
- Windows x64 μόνο μεταγλώττιση. Εκκρεμούν φυσική GPU, RDP και Internet. Διάβασε πρώτα [οδηγό δοκιμών και αποτελέσματα](PRETEST.el.txt). Οι παλαιότερες πληροφορίες και εικόνες που ακολουθούν είναι ιστορικές.

---

# GRGPU ∞ · BUILD

Μετά το sh build.sh εκτέλεσε σε Linux x64.
```sh
sh stations.sh
python3 tests/station.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/meet.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/swarm.py dist/linux-amd64/grgpu
sha256sum -c BINARY-SHA256.txt
```


Go 1.27.5, κέλυφος POSIX και Python 3.10+. Περιλαμβάνεται το vendor. Εκτέλεσε στη ρίζα. Σύγκρινε τα εκτελέσιμα με BENCHMARKS.md. Οι χρονικές σημάνσεις των πακέτων μπορεί να διαφέρουν. Για γραφικές δοκιμές χρειάζονται Playwright και απομονωμένο Chrome, για idle.py το psutil.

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
