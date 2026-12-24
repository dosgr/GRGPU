# GRGPU ∞ · DOCKER

Πρώτα εκτέλεσε sh stations.sh στον πηγαίο κώδικα. Παράδειγμα τοπικής δοκιμής.

Πειραματικό Dockerfile για τοπική δημιουργία με docker build -t grgpu-station . από τη ρίζα. Χρησιμοποίησε ιδιωτικό εγγράψιμο /data για UID 65532, ίδια θύρα TCP και στα δύο άκρα και διεύθυνση προσβάσιμη στους clients. Δεν δημιουργήθηκε εικόνα εδώ. Μην εκθέσεις δημόσια την υπηρεσία.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)

```sh
docker build -t grgpu-station .
docker run --rm --read-only --cap-drop=ALL --security-opt=no-new-privileges -v "$PWD/private:/data" -p 127.0.0.1:7443:7443 grgpu-station -role bundle -listen :7443 -advertise 127.0.0.1
```
