# SPDX-License-Identifier: Apache-2.0

"""Keep declared breaking changes off main except for upstream alpha promotion."""

import json
import os
import re
import sys


def routing_error(event):
    pull_request = event["pull_request"]
    if pull_request["base"]["ref"] != "main":
        return None

    head = pull_request["head"]
    if (
        head["ref"] == "alpha"
        and head["repo"] is not None
        and head["repo"]["full_name"] == event["repository"]["full_name"]
    ):
        return None

    title = pull_request["title"]
    body = pull_request["body"] or ""
    has_breaking_title = re.match(r"[\w-]+(?:\([^\r\n)]+\))?!:", title)
    has_breaking_footer = re.search(
        r"^BREAKING(?: CHANGE|-CHANGE):", body, re.MULTILINE
    )
    if has_breaking_title or has_breaking_footer:
        return (
            "Breaking changes must target alpha. Only a promotion PR from this "
            "repository's alpha branch may bring breaking changes into main."
        )
    return None


if __name__ == "__main__":
    with open(os.environ["GITHUB_EVENT_PATH"], encoding="utf-8") as event_file:
        error = routing_error(json.load(event_file))
    if error:
        print(error, file=sys.stderr)
        sys.exit(1)
    print("Alpha routing policy passed.")
