# SPDX-License-Identifier: Apache-2.0

import unittest

from check_alpha_routing import routing_error


def pull_request_event(title, body=None, base="main", head="feature", owner="substrait-io"):
    return {
        "repository": {"full_name": "substrait-io/substrait-go"},
        "pull_request": {
            "title": title,
            "body": body,
            "base": {"ref": base},
            "head": {
                "ref": head,
                "repo": {"full_name": f"{owner}/substrait-go"},
            },
        },
    }


class AlphaRoutingTests(unittest.TestCase):
    def test_allows_nonbreaking_changes_into_main(self):
        for title in ["fix: preserve output mode", "feat(plan): add a builder"]:
            with self.subTest(title=title):
                self.assertIsNone(routing_error(pull_request_event(title)))

    def test_rejects_breaking_titles_into_main(self):
        for title in ["feat!: remove legacy types", "fix(types)!: change nullability"]:
            with self.subTest(title=title):
                self.assertIsNotNone(routing_error(pull_request_event(title)))

    def test_rejects_breaking_footers_into_main(self):
        for footer in ["BREAKING CHANGE: remove old types", "BREAKING-CHANGE: remove old types"]:
            with self.subTest(footer=footer):
                event = pull_request_event("feat: update types", body=f"Update types.\n\n{footer}")
                self.assertIsNotNone(routing_error(event))

    def test_allows_changes_into_alpha(self):
        for title in ["feat!: remove legacy types", "fix: preserve output mode"]:
            with self.subTest(title=title):
                self.assertIsNone(routing_error(pull_request_event(title, base="alpha")))

    def test_allows_upstream_alpha_promotion_into_main(self):
        event = pull_request_event(
            "feat!: promote alpha", body="BREAKING CHANGE: remove legacy types", head="alpha"
        )
        self.assertIsNone(routing_error(event))

    def test_rejects_fork_alpha_promotion_into_main(self):
        event = pull_request_event("feat!: promote alpha", head="alpha", owner="contributor")
        self.assertIsNotNone(routing_error(event))

    def test_rejects_breaking_change_from_deleted_fork(self):
        event = pull_request_event("feat!: remove legacy types")
        event["pull_request"]["head"]["repo"] = None
        self.assertIsNotNone(routing_error(event))


if __name__ == "__main__":
    unittest.main()
