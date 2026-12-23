"""Fail when a previous GitHub owner remains in the repository."""
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
FORBIDDEN = ("ci-monk", "lpmatos")
SKIP_NAMES = {".git"}


class OwnerRefs(unittest.TestCase):
    def test_previous_owners_are_absent(self):
        hits = []
        for path in ROOT.rglob("*"):
            if not path.is_file() or any(part in SKIP_NAMES for part in path.parts):
                continue
            if path.resolve() == Path(__file__).resolve():
                continue
            try:
                text = path.read_text(encoding="utf-8")
            except UnicodeDecodeError:
                continue
            for token in FORBIDDEN:
                if token in text:
                    hits.append(f"{path.relative_to(ROOT)}: {token}")
        self.assertEqual(
            hits,
            [],
            "Replace previous GitHub owners with lpsm-dev:\n" + "\n".join(hits),
        )


if __name__ == "__main__":
    unittest.main()
