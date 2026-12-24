# GRGPU ∞ · DOCKER

First run sh stations.sh in the source tree. Private loopback example.

Experimental Dockerfile for local build only. Build with docker build -t grgpu-station . from the source directory. Use a private writable /data owned by UID 65532, map the same TCP port on both sides and choose an address reachable by your clients. Image was not built here. Do not expose a public endpoint.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)

```sh
docker build -t grgpu-station .
docker run --rm --read-only --cap-drop=ALL --security-opt=no-new-privileges -v "$PWD/private:/data" -p 127.0.0.1:7443:7443 grgpu-station -role bundle -listen :7443 -advertise 127.0.0.1
```
