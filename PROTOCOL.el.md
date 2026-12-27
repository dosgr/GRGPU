# GRGPU ∞ · v0.1.0-alpha.6d

[Current architecture / Τρέχουσα αρχιτεκτονική](docs/alpha6d/Technical.md) · [Guide / Οδηγίες](docs/alpha6d/Guide.md) · [Windows](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md)

## Historical reference / Ιστορικά στοιχεία

## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

**CPU · GPU — WebGPU · GPU — WebGL2**

Πειραματική προέκδοση για έμπιστες ιδιωτικές ομάδες. Ανυπόγραφα εκτελέσιμα. Χωρίς πλήρη ανεξάρτητο έλεγχο. Παραμένει η προειδοποίηση GO-2024-3218. Εκκρεμούν WebGL2 σε φυσική GPU μέσω Internet, άλλοι προσαρμογείς, RDP και μακροχρόνια σταθερότητα. Υποστηρίζεται μόνο ο ενσωματωμένος υπολογισμός Mandelbrot.

Client Windows x64 δοκιμασμένος από τον δημιουργό. Client και Station Linux x64 ελεγμένα αυτόματα σε loopback. Windows ARM64, Linux ARM64 και δύο macOS clients μόνο μεταγλώττιση. Αυτόνομα Station εκτός Linux x64 μόνο μεταγλώττιση. Η εγκατάσταση Windows χρησιμοποίησε το ενσωματωμένο Bundle.

Δοκιμασμένο commit εφαρμογής [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Οι αλλαγές δημοσίευσης αφορούν μόνο τεκμηρίωση, πακέτα και υποδομή GitHub.



Το απομακρυσμένο WebGL2 υποστηρίζει επαληθευμένα τμήματα. Το Info.Engine δηλώνει μηχανή σε ανάθεση και απάντηση. Η άδεια both αφορά CPU και WebGPU. Για WebGL2 δώσε webgl2 ή all. Ίδια έκδοση στα δύο άκρα. Βλ. οδηγό για τρέχουσα συμπεριφορά. Ακολουθούν ιστορικές σημειώσεις.

# GRGPU ∞ · PROTOCOL

Το Station v1 είναι ανεξάρτητη ιδιωτική πύλη. Η υπογεγραμμένη κάρτα grgpu://station/ φέρει Address, Pin, Token, Role, προαιρετικά Candidates, Expires, Signature. Το Address μένει ο πρώτος στόχος. Τα Candidates είναι επιπλέον host:port με την ίδια υπογραφή. Έλεγξε τον αποστολέα από άλλο κανάλι. TLS 1.3 με δέσμευση κλειδιού Ed25519. Ένα JSON έως 8192 byte με Token, Op, Room, Slot, Value. ping για έλεγχο, list για κρυπτογραφημένες εγγραφές, wait και dial για σύνδεση με κοινό Slot. Απάντηση OK και προαιρετικά Values πριν τη διαβίβαση. [Κωδικοποίηση](infra/infra.go) και [γέφυρα](bridge.go). Δεν παρέχεται άδεια υπολογισμού. [Κατανομή](DISTRIBUTED.el.md).

Η πρόσκληση grgpu://invite/ περιέχει JSON base64url χωρίς συμπλήρωση με Secret (προσωρινό PSK 32 byte σε hex), Addresses, Issuer, Version, προαιρετικά Stations, προαιρετικά Cards και Expires (δευτερόλεπτα Unix). Το Issuer είναι το ID του εκδότη. Το Stations κρατά έως τέσσερα pins. Το Cards μεταφέρει τις αντίστοιχες ιδιωτικές κάρτες Station, μαζί με το token, ώστε ο παραλήπτης να χρησιμοποιήσει το Relay χωρίς χωριστή ανταλλαγή κάρτας. Ο σύντομος κωδικός είναι κλειδί 8 χαρακτήρων, αποθηκευμένο κρυπτογραφημένα σε Station με υπηρεσία εύρεσης, και δουλεύει μόνο για client που μπορεί ήδη να ανοίξει αυτό το Station. Ο παραλήπτης χρησιμοποιεί την ταυτότητα Ed25519. Στο /grgpu/pair/1 ο εκδότης ελέγχει λήξη και προαιρετικό ID, καταναλώνει ατομικά το εισιτήριο και στέλνει κρυπτογραφημένα Group και Addresses. Η παροχή μένει κλειστή. Μία εκκρεμής πρόσκληση ανά κόμβο.

Ιδιωτικό libp2p IPv4 TCP με TLS 1.3 ή Noise και Yamux, προαιρετικό Circuit Relay v2. Η DHT /grgpu χρησιμοποιεί grgpu/GROUPLABEL/render-v1 όπου GROUPLABEL τα πρώτα 12 δεκαεξαδικά ψηφία SHA-256 του κλειδιού ομάδας. mDNS, έως 24 υποδείξεις PEX και χειροκίνητες διευθύνσεις. Κάθε ροή /grgpu/genesis/0.1.0 μεταφέρει ένα JSON ανά κατεύθυνση, έως 131072 bytes, με CloseWrite, απάντηση και EOF. Το caps επιστρέφει ταυτότητα, υλικό, διευθύνσεις, κατάσταση και Authorized. Για τοπική έγκριση δώσε στο grant JSON με ID, Engine cpu ή webgpu ή both και Seconds (0 μόνιμα). Ανάκληση με revoke και αποκλεισμός με block.

Το render δέχεται μόνο mandelbrot-i32-v1, πλευρά 128–1024 ανά 32, επαναλήψεις 32–1024, τυχαίο Job 16 byte σε hex, αρχική γραμμή Y ανά 32 και Attempt 1–100. Το result επιστρέφει Work, MS, Pixels σε base64 και Credit. Επαναϋπολογισμός κάθε byte πριν το PNG. Το receipt αφορά μόνο δοκιμαστικές μονάδες. Έως τέσσερις παράλληλες αναθέσεις, μία ανά πάροχο, 15 s κράτηση, 22 s επικοινωνία, 35 s παράθυρο ανάθεσης, 10 λεπτά συνολικά. Δες την ακριβή αριθμητική και τα παραδείγματα παρακάτω.

Η τοπική διεπαφή δέχεται POST στο 127.0.0.1 με X-Genesis από το ιδιωτικό session. Για σταθερή θύρα όρισε -listen. Το -map-port είναι προαιρετικό. Ο αναμεταδότης απαιτεί κοινή ομάδα και -relay-service, οι χρήστες -relay με την πλήρη διεύθυνσή του. Άμεση σύνδεση ή κοινό Station με Relay. Η λειτουργία σε CGNAT δεν έχει επιβεβαιωθεί.

Example request

    {"Kind":"render","Work":{"Type":"mandelbrot-i32-v1","Size":256,"Iterations":256,"Credits":false,"Job":"0123456789abcdef0123456789abcdef","Y":96,"Attempt":1}}

For column i and absolute row j compute cx = floor(i × 12288 / Size) − 8192, cy = floor(j × 12288 / Size) − 6144. Start x = y = k = 0. While k < Iterations and x²+y² ≤ 67108864 replace (x,y) simultaneously with (trunc((x²−y²)/4096)+cx, trunc(2xy/4096)+cy), increment k. Output (k mod 251)+1. No platform-dependent floating-point operations. Verification covers bytes before PNG compression. For 512×512 and 256 iterations the Go 1.27.5 grayscale PNG SHA-256 in the release test is ba16d274e9d63be4b0ccacc71bee7ee60667b713e8c527f771d2ebc2d89c22d0.

    grgpu -dir data status
    grgpu -dir data invite
    grgpu -dir data join - < private-invitation.json
    grgpu -dir data connect /ip4/192.168.1.25/tcp/4567/p2p/PEER_ID
    grgpu -dir data grant - < permission.json
    grgpu -dir data start - < policy.json
    grgpu -dir data submit - < manifest.json
    grgpu -dir data pause
    grgpu -dir data resume
    grgpu -dir data stop
    grgpu -dir data pause-job
    grgpu -dir data resume-job
    grgpu -dir data cancel
    grgpu -dir data quit



[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)
