# GRGPU ∞ · v0.1.0-alpha.6d · GENESIS_INSTALL

Normal clients bootstrap automatically. No server upgrade, open port or separate Station is needed for the documented relay exercise. Do not deploy example configs into production.

Η σύνδεση των clients γίνεται αυτόματα. Για τη συγκεκριμένη δοκιμή δεν χρειάζεται αναβάθμιση server, άνοιγμα θύρας ή χωριστό Station. Μη χρησιμοποιήσεις παραδείγματα σε παραγωγή.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

# GRGPU ∞ · εγκατάσταση δύο Genesis σε Linux x64 και σύνδεση δύο Windows Test Nodes

Έκδοση πακέτου: `0.1.0-alpha.6b`  
Πρωτόκολλο: `0.6a`  
Build: το συμβατό ζεύγος Windows client και Linux υποδομής αυτού του οδηγού. Το ακριβές commit γράφεται στο `BUILD.txt` του πακέτου.

Αυτό το κείμενο είναι οδηγός προετοιμασίας. Δεν έγινε εγκατάσταση σε πραγματικούς servers, δεν άνοιξαν θύρες και δεν άλλαξε firewall.

Το Linux x64 πακέτο χτίστηκε από την ίδια πηγή με τον νέο Windows client. Οι δοκιμές που έγιναν εδώ είναι Linux. Δεν αντικαθιστούν τις δοκιμές του Windows client.

Οι προηγούμενοι φάκελοι artifacts της alpha.5b και των παλαιότερων alpha.6a builds μένουν ανέπαφοι. Χρησιμοποίησε τα αρχεία του νέου φακέλου και έλεγξε το δικό του `SHA256SUMS.txt`.

Τα πακέτα αυτού του build εμπιστεύονται το δημόσιο κλειδί registry:

`214f53a31bd1dc37a1792523d05a1caf105820e683acf9001ef94142ca08421e`

Το ιδιωτικό seed δεν μπαίνει στο repository και δεν μπαίνει στο πακέτο των servers. Φύλαξέ το εκτός σύνδεσης. Αν δημιουργηθεί νέο authority key, ο client πρέπει να ξαναχτιστεί με το νέο δημόσιο κλειδί πριν διανεμηθεί. Μετά από αυτή τη διανομή, η ανανέωση του υπογεγραμμένου registry δεν απαιτεί νέα αναβάθμιση client.

Ο ενσωματωμένος κατάλογος είναι άδειος. Δεν περιέχει δημόσιες διευθύνσεις Genesis. Μην γράψεις στο registry διεύθυνση που δεν υπάρχει ακόμη.

## 1. Τι κατεβάζεις

Για τους δύο Linux servers:

- `GRGPU-alpha6a-linux-amd64-infra.tar.gz`
- `grgpu-linux-amd64`
- `SHA256SUMS.txt`
- `registry-authority.pub`

Για την υπογραφή, μόνο στον υπολογιστή που θα υπογράψει και όχι στους servers:

- το υπάρχον seed εκτός σύνδεσης που ταιριάζει με το δημόσιο κλειδί παραπάνω

Μην δημιουργήσεις νέο seed για αυτή την εγκατάσταση. Το νέο πακέτο των servers δεν περιέχει το seed. Η διαδικασία μελλοντικού production κλειδιού είναι στο `GRGPU-PRODUCTION-REGISTRY-KEY.el.md` και δεν εκτελείται τώρα.

Για τους δύο Windows Test Nodes χρησιμοποίησε τον νέο client της ίδιας πηγής:

- `GRGPU-alpha6a-windows-amd64-portable.zip`
- `grgpu-windows-amd64.exe`

Πριν την εγκατάσταση έλεγξε τα αθροίσματα:

```sh
sha256sum -c SHA256SUMS.txt
```

Στα Windows:

```bat
certutil -hashfile grgpu-windows-amd64.exe SHA256
certutil -hashfile GRGPU-alpha6a-windows-amd64-portable.zip SHA256
```

Τα αναμενόμενα αθροίσματα είναι στο `SHA256SUMS.txt`. Αν ένα άθροισμα δεν ταιριάζει, σταμάτα.

Άνοιγμα του Linux πακέτου:

```sh
tar -xzf GRGPU-alpha6a-linux-amd64-infra.tar.gz
cd GRGPU-alpha6a-linux-amd64-infra
chmod +x grgpu install-infra.sh
./grgpu -version
./grgpu registry show
```

Το `registry show` πρέπει να δείξει άδειο ενσωματωμένο registry και το δημόσιο κλειδί παραπάνω. Το binary είναι στατικό Linux x86-64.

## 2. Τι ανοίγει αργότερα και τι μένει κλειστό

Μην αλλάξεις firewall τώρα. Όταν αποφασίσεις την πραγματική εγκατάσταση, οι θύρες είναι αυτές:

- TCP 7741: mesh TLS 1.3. Αυτή είναι η μόνη θύρα που χρειάζονται από το Internet οι clients, οι Test Nodes, ο άλλος Genesis και αργότερα το Cursor Cloud.
- TCP 7742: health μόνο στο `127.0.0.1`. Μην το ανοίξεις προς τα έξω.
- UDP 7743: τοπικό beacon για το ίδιο δίκτυο. Δεν ανακαλύπτει κόμβους στο Internet. Δεν χρειάζεται για αυτή την εγκατάσταση.
- Οι Windows Test Nodes δεν ανοίγουν εισερχόμενη θύρα. Κάνουν μόνο εξερχόμενη σύνδεση προς την TCP 7741.
- Το Cursor Cloud δεν συνδέεται απευθείας στους Windows υπολογιστές. Και ο controller του Cursor και οι Test Nodes πρέπει να φτάνουν την TCP 7741 των Genesis.

Οι δύο Genesis είναι ισότιμοι. Δεν υπάρχει master server. Δύο Genesis του ίδιου χειριστή δεν είναι ανεξάρτητοι Byzantine validators.

## 3. Προετοιμασία κάθε Linux server

Κάνε τα ίδια βήματα και στους δύο servers. Άλλαξε μόνο το όνομα και το `peers`.

Χρειάζεται Linux x86-64 με systemd. Αντέγραψε το αποσυμπιεσμένο πακέτο στον server. Η αντιγραφή και η εγκατάσταση γίνονται μόνο όταν το αποφασίσεις. Αυτός ο οδηγός δεν τις εκτελεί.

```sh
sudo useradd --system --home /var/lib/grgpu-infra --shell /usr/sbin/nologin grgpu
sudo mkdir -p /var/lib/grgpu-infra /etc/grgpu
sudo cp grgpu /usr/local/bin/grgpu
sudo cp infra.example.json /etc/grgpu/infra.json
sudo cp grgpu-infra.service /etc/systemd/system/grgpu-infra.service
sudo cp registry-authority.pub /var/lib/grgpu-infra/registry-authority.pub
sudo chown -R grgpu:grgpu /var/lib/grgpu-infra
sudo chmod 0755 /usr/local/bin/grgpu
```

Το `install-infra.sh` αντιγράφει το binary, το παράδειγμα ρυθμίσεων και την υπηρεσία. Δεν δημιουργεί τον χρήστη `grgpu` και δεν αντιγράφει το `registry-authority.pub`. Κάνε αυτά τα δύο χειροκίνητα. Το script ξαναγράφει το `/etc/grgpu/infra.json` από το παράδειγμα, οπότε αν το ξανατρέξεις θα χάσεις τις ρυθμίσεις που έβαλες.

Άνοιξε το `/etc/grgpu/infra.json`.

Στο Genesis 01:

- `"name": "genesis-01"`
- `"peers": ["ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_02:7741"]`

Στο Genesis 02:

- `"name": "genesis-02"`
- `"peers": ["ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_01:7741"]`

Άφησε:

- `"listen": "0.0.0.0:7741"`
- `"health": "127.0.0.1:7742"`
- `"data": "/var/lib/grgpu-infra"`
- `"class": "genesis"`

Η δημόσια διεύθυνση είναι hostname ή δημόσια IPv4 που θα φτάνουν οι clients, με κατάληξη `:7741`. Μην βάλεις `0.0.0.0` και μην βάλεις διεύθυνση πριν υπάρξει ο server.

Μετά την πρώτη εκκίνηση, και μόνο αφού έχεις τα πραγματικά `id`, μπορείς να προσθέσεις pins. Το pin δένει τη διεύθυνση με το δημόσιο αναγνωριστικό του άλλου κόμβου:

```json
"pins": {
  "ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_02:7741": "ID_GENESIS_02"
}
```

Στο Genesis 02 βάλε το pin του Genesis 01.

Προεπιλεγμένα όρια, αν μείνουν όπως στο παράδειγμα: 64 peers, 128 συνδέσεις, 32 ταυτόχρονες εργασίες στο relay, 1 MiB ανά μήνυμα, 600 αιτήματα το λεπτό, 4 MiB/s, αποθήκευση 1024 MiB, log 8 MiB με 5 αντίγραφα, διατήρηση 168 ώρες.

## 4. Πρώτη εκκίνηση, μόνο όταν αποφασίσεις την εγκατάσταση

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now grgpu-infra
sudo systemctl status grgpu-infra --no-pager
curl -s http://127.0.0.1:7742/health
```

Το health πρέπει να απαντήσει από τον ίδιο τον server, με `"ok": true`, `"protocol": "0.6a"`, `"version": "0.1.0-alpha.6a"` και το πεδίο `id`. Κράτα το `id` κάθε κόμβου. Είναι 64 δεκαεξαδικοί χαρακτήρες.

Η πρώτη εκκίνηση δημιουργεί:

- `/var/lib/grgpu-infra/node.seed` — ιδιωτικό seed του κόμβου. Μην το αντιγράψεις αλλού και μην το βάλεις στο registry.
- το πιστοποιητικό TLS του κόμβου

Το `id` μένει το ίδιο όσο μένει το `node.seed`. Αν σβήσεις το `node.seed`, ο κόμβος αποκτά νέο `id` και το registry πρέπει να υπογραφεί ξανά.

Έλεγξε το journal αν το health δεν απαντά:

```sh
sudo journalctl -u grgpu-infra -n 100 --no-pager
```

Ο έλεγχος της TCP 7741 από άλλον υπολογιστή γίνεται μόνο αφού εσύ ανοίξεις αυτή τη θύρα. Μέχρι τότε οι δύο Genesis δεν θα συνδεθούν μεταξύ τους από το Internet, και οι clients δεν θα τους βρουν.

Όταν οι δύο κόμβοι βλέπουν ο ένας τον άλλον, το health δείχνει `peers` τουλάχιστον 1. Αν το ένα registry έχει ήδη μπει στον έναν Genesis, ο άλλος μπορεί να το παραλάβει στη σύνδεση peer, αφού ελέγξει την υπογραφή. Αντέγραψε πάντως το υπογεγραμμένο αρχείο και στους δύο.

## 5. Δημιουργία και υπογραφή του Genesis Registry

Η υπογραφή γίνεται σε υπολογιστή που δεν είναι οι Genesis servers. Μην αντιγράψεις το seed στους servers.

Μην τρέξεις `registry init` για αυτή την εγκατάσταση. Το υπάρχον seed ταιριάζει ήδη με το δημόσιο κλειδί που έχουν ο Windows client και το Linux πακέτο. Το `registry init` σε φάκελο χωρίς αυτό το seed δημιουργεί νέο κλειδί, και τα σημερινά πακέτα θα απορρίψουν το registry.

### 5.1 Φάκελος υπογραφής

Σε Linux, με το binary του πακέτου:

```sh
mkdir -p "$HOME/grgpu-registry-signer"
chmod 700 "$HOME/grgpu-registry-signer"
cp KEEP-OFFLINE-registry-authority.seed "$HOME/grgpu-registry-signer/registry-authority.seed"
chmod 600 "$HOME/grgpu-registry-signer/registry-authority.seed"
```

Στα Windows, με τον διορθωμένο `grgpu.exe`, βάλε το seed ως:

`%USERPROFILE%\grgpu-registry-signer\registry-authority.seed`

Το `registry sign` διαβάζει το seed από τον φάκελο δεδομένων που ορίζει το `-dir`. Δεν το διαβάζει από τον τρέχοντα φάκελο, εκτός αν το `-dir` δείχνει εκεί.

### 5.2 Αρχείο registry

Γράψε `registry.json` μόνο αφού έχεις τα πραγματικά `id` και τις πραγματικές δημόσιες διευθύνσεις:

```json
{
  "version": 1,
  "issued": 0,
  "nodes": [
    {
      "id": "ID_GENESIS_01",
      "name": "genesis-01",
      "class": "genesis",
      "address": "ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_01:7741",
      "protocol": "0.6a",
      "services": ["relay", "bootstrap", "discovery", "storage", "sync"]
    },
    {
      "id": "ID_GENESIS_02",
      "name": "genesis-02",
      "class": "genesis",
      "address": "ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_02:7741",
      "protocol": "0.6a",
      "services": ["relay", "bootstrap", "discovery", "storage", "sync"]
    }
  ]
}
```

Κανόνες:

- `id` είναι το πεδίο `id` του health, όχι το όνομα του server.
- `address` είναι η διεύθυνση που θα καλούν οι clients, πάντα με `:7741`.
- `class` είναι `genesis`.
- `protocol` είναι `0.6a`.
- Άφησε `"issued": 0`. Η υπογραφή βάζει την τρέχουσα ώρα Unix.
- Μην προσθέσεις `sig` ή `signer` με το χέρι.

### 5.3 Υπογραφή

Linux:

```sh
./grgpu -dir "$HOME/grgpu-registry-signer" registry sign registry.json > registry.signed.json
```

Windows:

```bat
grgpu.exe -dir "%USERPROFILE%\grgpu-registry-signer" registry sign registry.json > registry.signed.json
```

Το υπογεγραμμένο αρχείο πρέπει να έχει:

- `signer` ίσο με `214f53a31bd1dc37a1792523d05a1caf105820e683acf9001ef94142ca08421e`
- μη κενό `sig`
- `issued` μεγαλύτερο από 0

Έλεγχος πριν το βάλεις στους servers:

```sh
mkdir -p /tmp/grgpu-registry-check
./grgpu -dir /tmp/grgpu-registry-check registry install registry.signed.json
```

Αν η εντολή επιστρέψει σφάλμα, το αρχείο δεν γίνεται δεκτό. Πλαστή υπογραφή, λάθος κλειδί, άγνωστη κλάση, κενό `id` ή ασύμβατο πρωτόκολλο απορρίπτονται.

Μετά την υπογραφή, σβήσε το αντίγραφο του seed από τον υπολογιστή εργασίας αν δεν θα ξαναϋπογράψεις εκεί, και κράτα το αρχικό seed εκτός σύνδεσης.

### 5.4 Τοποθέτηση στους Genesis

```sh
sudo cp registry.signed.json /var/lib/grgpu-infra/registry.json
sudo chown grgpu:grgpu /var/lib/grgpu-infra/registry.json
sudo chmod 600 /var/lib/grgpu-infra/registry.json
```

Κάνε το και στους δύο servers. Δεν χρειάζεται νέο binary. Ο Genesis διαβάζει το `registry.json` όταν του ζητηθεί ο κατάλογος. Επανεκκίνηση είναι ασφαλής αν θέλεις να επιβεβαιώσεις ότι η υπηρεσία ξεκινά με το αρχείο στη θέση του:

```sh
sudo systemctl restart grgpu-infra
curl -s http://127.0.0.1:7742/health
```

Για νεότερο registry αργότερα, για παράδειγμα όταν προστεθεί τρίτος κόμβος: ενημέρωσε το `registry.json`, βάλε `"issued": 0` ή τιμή μεγαλύτερη από την προηγούμενη, υπόγραψε ξανά και αντικατέστησε το αρχείο. Παλαιότερο `issued` απορρίπτεται. Οι clients που έχουν ήδη συνδεθεί ζητούν `registry-get` και κρατούν το νεότερο έγκυρο registry χωρίς αναβάθμιση.

## 6. Πώς βρίσκουν οι clients τους Genesis

Ένας φρέσκος client αυτού του build δεν γνωρίζει δημόσια διεύθυνση. Το UDP beacon βοηθά μόνο στο τοπικό δίκτυο.

Η πρώτη σύνδεση γίνεται με έναν από τους δύο τρόπους:

1. Βάλε το `registry.signed.json` στον φάκελο δεδομένων του client ως `registry.json`, ή εγκατέστησέ το με `registry install`.
2. Ή δώσε μία γνωστή διεύθυνση Genesis. Αφού ο Genesis έχει το υπογεγραμμένο registry, ο client το ζητά με `registry-get`.

Στον Windows client, ο φάκελος δεδομένων είναι συνήθως:

`%APPDATA%\GRGPU-Genesis`

Εναλλακτικά, από το dashboard: Προχωρημένες ρυθμίσεις, έπειτα Διευθύνσεις Genesis. Βάλε `ΔΙΕΥΘΥΝΣΗ_01:7741,ΔΙΕΥΘΥΝΣΗ_02:7741`.

Ο client επαληθεύει την υπογραφή με το ενσωματωμένο δημόσιο κλειδί, κρατά κόμβους με σωστό πρωτόκολλο και κλάση, και συνδέεται με TLS 1.3 στην TCP 7741. Αν πέσει ο ένας Genesis, δοκιμάζει τον άλλον από τον ίδιο κατάλογο.

Χωρίς υπογεγραμμένο registry ή μία γνωστή διεύθυνση, η ανακάλυψη στο Internet δεν ξεκινά.

## 7. Δύο Windows Test Nodes και Cursor Cloud μέσω Genesis mesh

Αυτή η ενότητα περιγράφει τη σύνδεση που θα γίνει αργότερα. Τώρα δεν συνδέεται τίποτα, γιατί οι Genesis δεν έχουν εγκατασταθεί και η TCP 7741 δεν έχει ανοίξει.

Η διαδρομή είναι:

1. Ο Windows Test Node ανοίγει εξερχόμενη TLS σύνδεση προς έναν Genesis στην TCP 7741.
2. Ο controller στο Cursor Cloud ανοίγει και αυτός εξερχόμενη TLS σύνδεση προς έναν Genesis στην TCP 7741.
3. Ο Genesis προωθεί μόνο τα επιτρεπόμενα μηνύματα δοκιμής προς το όνομα του Test Node.
4. Το Cursor Cloud δεν χρειάζεται εισερχόμενη πρόσβαση στον Windows υπολογιστή.

Ο controller και κάθε Test Node πρέπει να χρησιμοποιούν το ίδιο πρωτόκολλο `0.6a`. Για τα Windows χρησιμοποίησε το νέο portable πακέτο αυτού του build. Για το Cursor Cloud χρησιμοποίησε το Linux x64 binary της ίδιας πηγής.

### 7.1 Προϋποθέσεις, μετά την εγκατάσταση που θα εγκρίνεις

- Και οι δύο Genesis τρέχουν και το health τους είναι `ok`.
- Το υπογεγραμμένο registry είναι και στους δύο Genesis.
- Η TCP 7741 είναι ανοιχτή προς τους Genesis από το Internet, ώστε να φτάνουν οι Windows Test Nodes και το Cursor Cloud.
- Η TCP 7742 μένει στο localhost.
- Κάθε Windows υπολογιστής έχει τον διορθωμένο `grgpu.exe`.
- Δεν ανοίγεις θύρα διαχείρισης στα Windows.

### 7.2 Controller στο Cursor Cloud

Σε επόμενη συνεδρία, όταν οι servers υπάρχουν και η θύρα έχει ανοίξει από εσένα:

```sh
mkdir -p /var/tmp/grgpu-cursor-controller
chmod 700 /var/tmp/grgpu-cursor-controller
./grgpu -dir /var/tmp/grgpu-cursor-controller -headless -local-only -developer-api
```

Το `-local-only` κρατά τον τοπικό listener του controller στο loopback. Η σύνδεση προς τον Genesis είναι εξερχόμενη.

Περίμενε να δημιουργηθεί το `/var/tmp/grgpu-cursor-controller/developer-api.json`. Το αρχείο περιέχει `port` και `token` του τοπικού developer API. Μην το στείλεις σε άλλον υπολογιστή.

Δημιούργησε ένα pairing για κάθε Test Node. Το pairing λήγει σε 900 δευτερόλεπτα:

```sh
python3 - <<'PY'
import json, urllib.request
api = json.load(open("/var/tmp/grgpu-cursor-controller/developer-api.json"))
req = urllib.request.Request(
    f"http://127.0.0.1:{api['port']}/dev/v1/pair-create",
    data=b"{}",
    method="POST",
    headers={"X-GRGPU-Dev": api["token"], "Content-Type": "application/json"},
)
out = json.load(urllib.request.urlopen(req))
print(out["id"])
print(out["payload"])
PY
```

Κράτα χωριστά:

- το `id`. Αυτό είναι το grant.
- το `payload`. Αρχίζει με `grgpu-test-pair-v1.` και δεν είναι Recovery QR.

Το αρχείο `test-mac-<grant>` μένει μόνο στον φάκελο του controller. Χωρίς αυτό το αρχείο το Cursor Cloud δεν μπορεί να τρέξει απομακρυσμένη δοκιμή. Μην το στείλεις στον Test Node και μην το βάλεις σε συνομιλία.

Φτιάξε δεύτερο pairing για τον δεύτερο Test Node, με τον ίδιο τρόπο. Κάθε Test Node παίρνει δικό του payload.

### 7.3 Αποδοχή στον Windows Test Node

Άνοιξε τον νέο client με `START.bat`. Στο dashboard άνοιξε τις Προχωρημένες ρυθμίσεις και πάτα Αποδοχή Developer Pairing.

Επικόλλησε το payload, διάλεξε το PNG του pairing ή σύρε την εικόνα. Το payload αρχίζει με `grgpu-test-pair-v1.`. Αν δώσεις Recovery QR, η αποδοχή απορρίπτεται.

Πάτα Αποδοχή. Το dashboard επιβεβαιώνει ότι το pairing έγινε δεκτό. Το token δεν εμφανίζεται και δεν αντιγράφεται στο Cursor Cloud.

Κάνε την αποδοχή πριν λήξει το pairing, μέσα σε 900 δευτερόλεπτα. Τα αρχεία του grant μένουν στον φάκελο δεδομένων του client, συνήθως `%APPDATA%\GRGPU-Genesis`.

Επανάλαβε στον δεύτερο Windows υπολογιστή με το δεύτερο payload.

Αν ο φάκελος δεδομένων δεν είναι το `%APPDATA%\GRGPU-Genesis`, ο Test Node πρέπει να ξεκινήσει με τον ίδιο φάκελο στον οποίο έγινε η αποδοχή.

### 7.4 Εκκίνηση των Test Nodes

Στον πρώτο υπολογιστή:

```bat
grgpu.exe test-node -name win-test-01 -genesis ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_01:7741
```

Στον δεύτερο:

```bat
grgpu.exe test-node -name win-test-02 -genesis ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_02:7741
```

Άφησε και τα δύο παράθυρα ανοιχτά. Η σύνδεση είναι εξερχόμενη. Αν κοπεί, ο Test Node ξαναδοκιμάζει.

Αν το υπογεγραμμένο registry έχει ήδη μπει στον φάκελο δεδομένων του Test Node ως `registry.json`, το `-genesis` μπορεί να παραλειφθεί και χρησιμοποιείται η πρώτη διεύθυνση του registry. Για την πρώτη δοκιμή προτίμησε το ρητό `-genesis`.

Τα ονόματα `win-test-01` και `win-test-02` πρέπει να μείνουν ίδια όταν το Cursor ζητήσει τη δοκιμή.

### 7.5 Κλήση από το Cursor Cloud μέσω MCP

Ο controller του Cursor χρησιμοποιεί τον ίδιο φάκελο όπου δημιουργήθηκαν τα pairings, ώστε να υπάρχει το `test-mac-<grant>`:

```sh
./grgpu -dir /var/tmp/grgpu-cursor-controller mcp
```

Το MCP διαβάζει JSON-RPC από το stdin, ένα μήνυμα ανά γραμμή. Πρώτα `initialize`, μετά `tools/call`.

Λίστα Test Nodes που φαίνονται στο mesh:

```json
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"grgpu_test_nodes","arguments":{"genesis":"ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_01:7741"}}}
```

Μία δοκιμή στον πρώτο κόμβο:

```json
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"grgpu_test_remote","arguments":{"genesis":"ΔΗΜΟΣΙΑ_ΔΙΕΥΘΥΝΣΗ_GENESIS_01:7741","node":"win-test-01","grant":"GRANT_ID","op":"ping"}}}
```

Ίδια κλήση για `win-test-02`, με το δικό του grant. Ο controller μπορεί να καλέσει οποιονδήποτε από τους δύο Genesis, αρκεί οι Genesis να είναι συνδεδεμένοι μεταξύ τους. Αν ο Test Node είναι στον άλλον Genesis, το μήνυμα προωθείται στο mesh.

Επιτρεπόμενες δοκιμές μόνο:

- `ping`
- `health`
- `capabilities`
- `identity-status`
- `job-montecarlo`

Το αίτημα μεταφέρει grant, nonce και HMAC. Δεν μεταφέρει token. Shell, προσωπικά αρχεία, Recovery QR και ιδιωτικά κλειδιά απορρίπτονται.

Άλλα εργαλεία MCP: `grgpu_health`, `grgpu_capabilities`, `grgpu_infra_status`, `grgpu_test_run`, `grgpu_test_stop`.

Για διακοπή:

```json
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"grgpu_test_stop","arguments":{}}}
```

Η Διακοπή δοκιμών στον controller ανακαλεί τις τοπικές εξουσιοδοτήσεις και στέλνει διακοπή με το MAC της εξουσιοδότησης στους Test Nodes που απαντούν μέσω Genesis. Αν ένας κόμβος δεν απαντήσει, η εξουσιοδότησή του μένει μέχρι να λάβει τη διακοπή ή να λήξει. Το κλείσιμο της διαδικασίας `test-node` σταματά τη διεργασία, αλλά δεν αντικαθιστά την ανάκληση.

Η αποδοχή του Developer Pairing γίνεται από το dashboard: Προχωρημένες ρυθμίσεις, Αποδοχή Developer Pairing, με επικόλληση, PNG ή drag and drop. Το token δεν εμφανίζεται. Η ανάκτηση ταυτότητας δέχεται το PNG του Recovery QR. Οι δύο διαδικασίες μένουν χωριστές. Η ασφαλής δοκιμή τους από τον δημιουργό περιγράφεται στο `GRGPU-SAFE-RECOVERY-AND-TESTLAB.el.md`.

### 7.6 Τι δεν έχει γίνει ακόμη

- Δεν εγκαταστάθηκαν οι δύο Linux servers.
- Δεν υπογράφηκε registry με πραγματικές διευθύνσεις.
- Δεν ανοίχτηκε TCP 7741.
- Δεν συνδέθηκαν οι Windows Test Nodes.
- Δεν συνδέθηκε το Cursor Cloud στο Genesis mesh.

Η σύνδεση Cursor Cloud μπορεί να δοκιμαστεί μόνο αφού εσύ εγκρίνεις την εγκατάσταση, ανοίξεις την TCP 7741 και δώσεις τις πραγματικές διευθύνσεις.

## 8. Απεγκατάσταση, όταν υπάρξει εγκατάσταση

```sh
sudo systemctl disable --now grgpu-infra
sudo rm -f /usr/local/bin/grgpu /etc/systemd/system/grgpu-infra.service
sudo systemctl daemon-reload
```

Τα `/var/lib/grgpu-infra` και `/etc/grgpu` μένουν μέχρι να τα σβήσεις εσύ. Το `node.seed` είναι η ταυτότητα του κόμβου. Αν το κρατήσεις, η επανεγκατάσταση κρατά το ίδιο `id`.
