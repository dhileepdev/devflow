import unittest

from runner import Result, overall_status


class QualityGateTests(unittest.TestCase):

    def test_all_required_pass(self):
        results = [
            Result("Go", "PASS", True),
            Result("Rego", "PASS", True),
        ]

        self.assertEqual(
            overall_status(results),
            "PASS",
        )

    def test_required_failure(self):
        results = [
            Result("Go", "PASS", True),
            Result("Rego", "FAIL", True),
        ]

        self.assertEqual(
            overall_status(results),
            "FAIL",
        )

    def test_required_missing(self):
        results = [
            Result("Go", "PASS", True),
            Result(
                "Integration",
                "NOT_CONFIGURED",
                True,
            ),
        ]

        self.assertEqual(
            overall_status(results),
            "ERROR",
        )

    def test_optional_missing(self):
        results = [
            Result("Go", "PASS", True),
            Result(
                "Python",
                "NOT_CONFIGURED",
                False,
            ),
        ]

        self.assertEqual(
            overall_status(results),
            "PASS",
        )

    def test_required_timeout(self):
        results = [
            Result("Go", "ERROR", True),
        ]

        self.assertEqual(
            overall_status(results),
            "ERROR",
        )

    def test_failure_precedence(self):
        results = [
            Result("Go", "ERROR", True),
            Result("Rego", "FAIL", True),
        ]

        self.assertEqual(
            overall_status(results),
            "FAIL",
        )


if __name__ == "__main__":
    unittest.main()
