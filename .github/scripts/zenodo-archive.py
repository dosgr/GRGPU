#!/usr/bin/env python3
"""Prepare a Zenodo draft for a future GRGPU release. Never publishes."""
from __future__ import annotations

import json
import os
import sys
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
META = ROOT / ".zenodo.json"
WORKFLOW = ROOT / ".github/workflows/zenodo-archive.yml"
FORBIDDEN_PUBLISH = "/actions/publish"


def load_meta() -> dict:
    data = json.loads(META.read_text(encoding="utf-8"))
    if data.get("title") != "GRGPU ∞ — Global Resources GPU":
        raise SystemExit("unexpected Zenodo title")
    description = data.get("description", "")
    if "The Torrent of Computing Power" not in description and "The BitTorrent of Computing Power" not in description:
        raise SystemExit("tagline missing from Zenodo description")
    if not data.get("version"):
        raise SystemExit("version missing")
    if data.get("upload_type") != "software":
        raise SystemExit("upload_type must be software")
    return data


def assert_workflow_stops_at_draft() -> None:
    text = WORKFLOW.read_text(encoding="utf-8")
    if FORBIDDEN_PUBLISH in text or "actions/publish" in text:
        raise SystemExit("workflow must not publish")
    if "ZENODO_TOKEN" not in text:
        raise SystemExit("workflow must read the token from a secret")
    if "secrets.ZENODO_TOKEN" not in text:
        raise SystemExit("token must come from GitHub secrets")


def dry_run() -> None:
    meta = load_meta()
    assert_workflow_stops_at_draft()
    token_present = bool(os.environ.get("ZENODO_TOKEN"))
    print("mode: dry-run")
    print("title:", meta["title"])
    print("version:", meta["version"])
    print("publish: disabled")
    print("token configured:", "yes" if token_present else "no")
    print("draft upload: skipped")


def request(method: str, url: str, token: str, payload: dict | None = None) -> dict:
    body = None if payload is None else json.dumps(payload).encode()
    req = urllib.request.Request(
        url,
        data=body,
        method=method,
        headers={
            "Authorization": f"Bearer {token}",
            "Content-Type": "application/json",
            "Accept": "application/json",
            "User-Agent": "GRGPU-zenodo-archive/1.0",
        },
    )
    try:
        with urllib.request.urlopen(req) as response:
            raw = response.read().decode()
    except urllib.error.HTTPError as exc:
        detail = exc.read().decode()[:500]
        raise SystemExit(f"Zenodo request failed: {exc.code} {detail}") from exc
    return json.loads(raw) if raw else {}


def create_draft() -> None:
    meta = load_meta()
    assert_workflow_stops_at_draft()
    token = os.environ.get("ZENODO_TOKEN", "")
    if not token:
        raise SystemExit("ZENODO_TOKEN is not configured; draft upload refused")
    if os.environ.get("ZENODO_ALLOW_DRAFT") != "yes":
        raise SystemExit("draft upload requires ZENODO_ALLOW_DRAFT=yes")
    if os.environ.get("ZENODO_CREATE_DRAFT") != "yes":
        raise SystemExit("draft creation stays off until production credentials are approved")
    base = os.environ.get("ZENODO_API", "https://zenodo.org/api").rstrip("/")
    created = request(
        "POST",
        f"{base}/deposit/depositions",
        token,
        {"metadata": {
            "title": meta["title"],
            "upload_type": meta["upload_type"],
            "description": meta["description"],
            "creators": meta["creators"],
            "access_right": meta["access_right"],
            "license": meta["license"],
            "version": meta["version"],
        }},
    )
    deposition_id = created.get("id")
    if not deposition_id:
        raise SystemExit("Zenodo did not return a draft id")
    if created.get("submitted"):
        raise SystemExit("refusing a deposition that is already submitted")
    print("draft id:", deposition_id)
    print("publish: not requested")
    print("note: file upload for a future release is a separate approved step")


def main() -> None:
    mode = sys.argv[1] if len(sys.argv) > 1 else "dry-run"
    if mode == "dry-run":
        dry_run()
        return
    if mode == "draft-probe":
        create_draft()
        return
    raise SystemExit("mode must be dry-run or draft-probe")


if __name__ == "__main__":
    main()
