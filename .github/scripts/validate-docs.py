#!/usr/bin/env python3
"""Validate supplementary documentation, citation metadata and Pages links."""
from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
REQUIRED = [
    "README.md",
    "README.el.md",
    "CITATION.cff",
    "codemeta.json",
    "LICENSE",
    "LICENSE-DOCS",
    "SECURITY.md",
    "SUPPORT.md",
    "SUPPORT.el.md",
    "DEVELOPERS.md",
    "DEVELOPERS.el.md",
    "GOVERNANCE.md",
    "GOVERNANCE.el.md",
    "AGENTS.md",
    "docs/index.html",
]
LINK = re.compile(r"\[[^\]]+\]\(([^)]+)\)")
VERSION_DOI = "10.5281/zenodo.25673944"
CONCEPT_DOI = "10.5281/zenodo.25638791"
SWH_REV = "swh:1:rev:e295f53daf54ef123a0ad7f16c854ae93fbc4ccf"


def fail(message: str) -> None:
    raise SystemExit(message)


def check_required() -> None:
    missing = [name for name in REQUIRED if not (ROOT / name).is_file()]
    if missing:
        fail("missing files: " + ", ".join(missing))


def check_citation() -> None:
    text = (ROOT / "CITATION.cff").read_text(encoding="utf-8")
    for needle in (
        "cff-version: 1.2.0",
        "Kekempanos",
        "AGPL-3.0-only",
        CONCEPT_DOI,
        VERSION_DOI,
        "0.1.0-alpha.6d",
    ):
        if needle not in text:
            fail(f"CITATION.cff missing {needle}")
    if "The Torrent of Computing Power" not in text:
        fail("CITATION.cff missing the official slogan")
    if "sharing CPU and GPU computing power" not in text:
        fail("CITATION.cff must describe the broader CPU and GPU sharing goal")
    meta = json.loads((ROOT / "codemeta.json").read_text(encoding="utf-8"))
    if meta.get("license") != "https://spdx.org/licenses/AGPL-3.0-only":
        fail("codemeta.json license changed")
    identifiers = json.dumps(meta)
    if CONCEPT_DOI not in identifiers or VERSION_DOI not in identifiers or SWH_REV not in identifiers:
        fail("codemeta.json missing DOI or SWHID")


def check_pages() -> None:
    html = (ROOT / "docs/index.html").read_text(encoding="utf-8")
    for needle in (
        "v0.1.0-alpha.6d",
        CONCEPT_DOI,
        VERSION_DOI,
        "swh:1:rev:e295f53daf54ef123a0ad7f16c854ae93fbc4ccf",
        "https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.6d",
        'lang="el"',
        "EXPERIMENTAL ALPHA PRE-RELEASE",
        'rel="canonical"',
        "https://dosgr.github.io/GRGPU/",
        'property="og:title"',
        'property="og:image"',
        'name="twitter:card"',
        "archive.softwareheritage.org/badge/swh:1:rev:e295f53daf54ef123a0ad7f16c854ae93fbc4ccf/",
        "swh:1:rel:b10960e4d2827008445a1a37ab3ceb71690624ee",
        "The Torrent of Computing Power",
        "sharing CPU and GPU computing power",
        "Broader workloads remain future work",
    ):
        if needle not in html:
            fail(f"docs/index.html missing {needle}")
    for name in ("docs/robots.txt", "docs/sitemap.xml"):
        if not (ROOT / name).is_file():
            fail(f"missing {name}")
    if "paypal.me" in html.lower():
        fail("PayPal payment links must stay disabled")
    if "PayPal stays disabled" not in html or "PayPal μένει απενεργοποιημένο" not in html:
        fail("Pages must state that PayPal stays disabled")


def check_relative_links() -> None:
    docs = [
        ROOT / "README.md",
        ROOT / "README.el.md",
        ROOT / "SUPPORT.md",
        ROOT / "SUPPORT.el.md",
        ROOT / "DEVELOPERS.md",
        ROOT / "DEVELOPERS.el.md",
        ROOT / "COMMUNITY.md",
        ROOT / "COMMUNITY.el.md",
        ROOT / "SCIENTIFIC.md",
        ROOT / "SCIENTIFIC.el.md",
    ]
    for path in docs:
        text = path.read_text(encoding="utf-8")
        for target in LINK.findall(text):
            if target.startswith(("http://", "https://", "mailto:", "#")):
                continue
            clean = target.split("#", 1)[0]
            if not clean:
                continue
            resolved = (path.parent / clean).resolve()
            if not resolved.exists():
                fail(f"{path.name} broken relative link: {target}")


def check_license() -> None:
    license_text = (ROOT / "LICENSE").read_text(encoding="utf-8", errors="replace")
    if "GNU AFFERO GENERAL PUBLIC LICENSE" not in license_text:
        fail("LICENSE is no longer AGPL")
    docs = (ROOT / "LICENSE-DOCS").read_text(encoding="utf-8", errors="replace")
    if "Attribution-ShareAlike 4.0" not in docs and "CC BY-SA 4.0" not in docs:
        fail("LICENSE-DOCS is no longer CC BY-SA 4.0")


def main() -> None:
    check_required()
    check_citation()
    check_pages()
    check_relative_links()
    check_license()
    print("documentation validation passed")


if __name__ == "__main__":
    sys.exit(main())
