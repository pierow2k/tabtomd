"""Exercise corpus maintenance against the actual fuzz functions in isolation."""

from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


SCRIPT = Path(__file__).resolve().with_name("fuzz_corpus.py")
ROOT = SCRIPT.parent.parent
TARGET = Path("internal/tabto/testdata/fuzz/FuzzMarkdownAlignment")
VALID = b'go test fuzz v1\nstring("a|b")\n'
SKIPPED = b'go test fuzz v1\nstring("a\\tb")\n'


class CorpusTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name)
        for filename in ("go.mod", "go.sum"):
            shutil.copy(ROOT / filename, self.root)
        shutil.copytree(ROOT / "internal", self.root / "internal",
                        ignore=shutil.ignore_patterns("testdata"))
        self.target = self.root / TARGET
        self.target.mkdir(parents=True)

    def tool(self, *args, success=True):
        result = subprocess.run([sys.executable, SCRIPT, *args], cwd=self.root,
                                stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        self.assertEqual(result.returncode == 0, success, result.stdout)
        return result.stdout

    def test_replay(self):
        (self.target / "one").write_bytes(VALID)
        self.assertIn("0 skipped", self.tool("validate"))
        (self.target / "two").write_bytes(VALID)
        self.assertIn("Duplicate seeds", self.tool("validate", success=False))

    def test_reject_skipped_and_invalid(self):
        seed = self.target / "one"
        seed.write_bytes(SKIPPED)
        self.assertIn("Skipped seed", self.tool("validate", success=False))
        seed.write_bytes(b"bad data")
        self.assertIn("one", self.tool("validate", success=False))

    def test_import_only_new_passing_inputs(self):
        source = self.root / "cache" / "tabto" / TARGET.name
        source.mkdir(parents=True)
        (source / "a").write_bytes(VALID)
        (source / "b").write_bytes(VALID)
        (source / "c").write_bytes(SKIPPED)
        self.assertIn("Added 1 files", self.tool("import", "cache", "--export", "review"))
        self.assertFalse(list(self.target.iterdir()))
        self.tool("import", "review", "cache")
        self.assertEqual([p.read_bytes() for p in self.target.iterdir()], [VALID])
        self.assertIn("Added 0 files", self.tool("import", "cache"))
        self.tool("validate")

    def test_bad_import_leaves_existing_files_untouched(self):
        (self.target / "regression").write_bytes(VALID)
        source = self.root / "cache" / "tabto" / TARGET.name
        source.mkdir(parents=True)
        (source / "good").write_bytes(VALID.replace(b"a|b", b"other"))
        (source / "malformed").write_bytes(b"invalid seed")
        self.tool("import", "cache", success=False)
        self.assertEqual([p.read_bytes() for p in self.target.iterdir()], [VALID])


if __name__ == "__main__":
    unittest.main()
