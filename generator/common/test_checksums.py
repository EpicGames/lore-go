"""
Copyright Epic Games, Inc. All Rights Reserved.

Tests for checksums.read_sha256sums.
"""

import os
import tempfile
import unittest

from checksums import read_sha256sums

DIGEST_A = "a" * 64
DIGEST_B = "B" * 64


class ReadSha256sumsTest(unittest.TestCase):
    def read(self, content):
        with tempfile.NamedTemporaryFile(
            "w", suffix=".txt", delete=False, encoding="utf-8", newline=""
        ) as sums:
            sums.write(content)
        self.addCleanup(os.remove, sums.name)
        return read_sha256sums(sums.name)

    def test_formats(self):
        pins = self.read(
            f"\ufeff{DIGEST_A}  liblore-v1.0.0-x86_64-unknown-linux-gnu.tar.gz\r\n"
            "\n"
            f"{DIGEST_B} *dist/liblore-v1.0.0-x86_64-pc-windows-msvc.zip\n"
        )
        self.assertEqual(
            pins,
            {
                "liblore-v1.0.0-x86_64-unknown-linux-gnu.tar.gz": DIGEST_A,
                "liblore-v1.0.0-x86_64-pc-windows-msvc.zip": DIGEST_B.lower(),
            },
        )

    def test_repeated_name_same_digest(self):
        pins = self.read(f"{DIGEST_A}  a.zip\n{DIGEST_A}  a.zip\n")
        self.assertEqual(pins, {"a.zip": DIGEST_A})

    def test_refused(self):
        for content in (
            "not a checksum line\n",
            f"{DIGEST_A[:-1]}  a.zip\n",
            f"{DIGEST_A}  a\".zip\n",
            f"{DIGEST_A}  a.zip\n{'c' * 64}  a.zip\n",
        ):
            with self.subTest(content=content), self.assertRaises(ValueError):
                self.read(content)


if __name__ == "__main__":
    unittest.main()
