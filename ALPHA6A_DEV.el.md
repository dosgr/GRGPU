# GRGPU ∞ · developer API, σύζευξη, MCP · alpha.6a

Το developer API μένει κλειστό αν ο κόμβος δεν ξεκινήσει με `-developer-api`. Ακούει μόνο στο `127.0.0.1`.

```sh
grgpu -headless -developer-api
grgpu mcp
```

Το Developer pairing QR χρησιμοποιεί `grgpu-test-pair-v1`. Δεν είναι Recovery QR. Λήγει, ανακαλείται και σταματά με το Stop tests.

Επιτρεπόμενες δοκιμές: `ping`, `health`, `capabilities`, `identity-status`, `job-montecarlo`. Το shell, τα αρχεία και τα ιδιωτικά κλειδιά απορρίπτονται.

Εργαλεία MCP: `grgpu_health`, `grgpu_capabilities`, `grgpu_infra_status`, `grgpu_test_run`.

Τοπικές λειτουργίες alpha.6b στο loopback API: `network-explorer`, `presence-settings`, `presence-set`, `connect-public`, `donate-status`, `donate-start`, `donate-pause`, `donate-stop`, `support-config`. Το `infra-status` επιστρέφει δημόσια ονόματα χωρίς σημεία σύνδεσης. Το `infra-advanced` επιστρέφει σημεία σύνδεσης για εξουσιοδοτημένα διαγνωστικά.

Αυτό το περιβάλλον δεν φτάνει τους Windows υπολογιστές του δημιουργού. Οι δοκιμές εδώ χρησιμοποιούν τοπικές διεργασίες.

## Αναβάθμιση

```sh
grgpu update verify manifest.json package PUBHEX
grgpu update apply manifest.json package PUBHEX DEST
grgpu update rollback DEST
```

Οι αυτόματες αναβαθμίσεις μένουν κλειστές. Το apply κρατά το προηγούμενο binary ως `grgpu.prev`.
