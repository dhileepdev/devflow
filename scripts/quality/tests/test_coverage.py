import tempfile
import unittest

from pathlib import Path

from coverage import (
    go_coverage,
    rego_coverage,
    python_coverage,
)


class CoverageTests(unittest.TestCase):

    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)

    def tearDown(self):
        self.temp.cleanup()

    def fixture(self, name, content):
        path = self.root / name
        path.write_text(content, encoding="utf-8")
        return path

    def test_go_coverage(self):
        path = self.fixture(
            "coverage.txt",
            "total: (statements) 82.4%\n",
        )

        self.assertEqual(
            go_coverage(path),
            82.4,
        )

    def test_go_missing(self):
        self.assertIsNone(
            go_coverage(self.root / "missing.txt")
        )

    def test_go_invalid(self):
        path = self.fixture(
            "coverage.txt",
            "total: (statements) 120%",
        )

        self.assertIsNone(go_coverage(path))

    def test_rego_coverage(self):
        path = self.fixture(
            "coverage.json",
            '{"coverage": 91.2}',
        )

        self.assertEqual(
            rego_coverage(path),
            91.2,
        )

    def test_rego_invalid_json(self):
        path = self.fixture(
            "coverage.json",
            "{",
        )

        self.assertIsNone(rego_coverage(path))

    def test_rego_boolean(self):
        path = self.fixture(
            "coverage.json",
            '{"coverage": true}',
        )

        self.assertIsNone(rego_coverage(path))

    def test_python_coverage(self):
        path = self.fixture(
            "coverage.xml",
            '<coverage line-rate="0.75"/>',
        )

        self.assertEqual(
            python_coverage(path),
            75.0,
        )

    def test_python_invalid(self):
        path = self.fixture(
            "coverage.xml",
            "<coverage>",
        )

        self.assertIsNone(python_coverage(path))


if __name__ == "__main__":
    unittest.main()
