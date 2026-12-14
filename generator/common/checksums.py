"""
Copyright Epic Games, Inc. All Rights Reserved.

Reads the SHA-256 pins of the Lore release artifacts.
"""

import os
import re

# A sha256sum line: 64 hex digits, a space, an optional '*' (binary mode) and
# the file name.
LINE_RE = re.compile(r"^([0-9a-fA-F]{64}) [ *](.+)$")
# Artifact names are baked into Go string literals, so only these characters
# are accepted.
NAME_RE = re.compile(r"^[A-Za-z0-9._+-]+$")


def read_sha256sums(path):
    """
    Returns {artifact name: lowercase hex SHA-256} from a file in sha256sum
    format. Names are reduced to their base name. Blank lines are skipped; any
    other line that does not parse, a base name outside NAME_RE, or a name
    listed twice with different digests raises ValueError.
    """
    pins = {}
    with open(path, "r", encoding="utf-8-sig") as sums:
        for number, line in enumerate(sums, 1):
            line = line.rstrip("\r\n")
            if not line.strip():
                continue
            match = LINE_RE.match(line)
            if not match:
                raise ValueError(f"{path}:{number}: not a sha256sum line")
            digest = match.group(1).lower()
            name = os.path.basename(match.group(2).replace("\\", "/"))
            if not NAME_RE.match(name):
                raise ValueError(f"{path}:{number}: unsupported file name {name!r}")
            if pins.get(name, digest) != digest:
                raise ValueError(f"{path}:{number}: conflicting digest for {name}")
            pins[name] = digest
    return pins
