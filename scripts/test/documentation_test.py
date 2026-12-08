#!/usr/bin/env python3
# Purpose: Verify documentation checks distinguish broken references from examples and external links.
# Pattern: Temporary repository contract tests.
# Usage: python3 -B -m unittest discover -s scripts/test -p '*_test.py' -v.
# Related: scripts/test/documentation.py, docs/development.md.
import tempfile
from pathlib import Path
import unittest

import documentation


class DocumentationTests(unittest.TestCase):
    def inspect(self, files):
        with tempfile.TemporaryDirectory(prefix="meca-documentation-") as directory:
            root = Path(directory)
            for name, body in files.items():
                target = root / name
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_text(body, encoding="utf-8")
            return documentation.check_documents(root, files)

    def test_headings_duplicates_unicode_and_explicit_ids(self):
        count, links, errors = self.inspect({
            "README.md": "# API `Call`\n## API `Call`\n## API `Call`\n## Résumé\n<a id='custom'></a>\n"
                         "[one](#api-call) [two](#api-call-1) [three](#api-call-2) "
                         "[unicode](#résumé) [html](#custom)\n",
        })
        self.assertEqual((count, links, errors), (1, 5, []))

    def test_relative_paths_spaces_titles_and_reference_links(self):
        count, links, errors = self.inspect({
            "README.md": "[inline](<docs/My Guide.md#usage> \"title\")\n"
                         "[reference][guide]\n[guide][]\n[guide]\n"
                         "[guide]: docs/My%20Guide.md#usage\n",
            "docs/My Guide.md": "Usage\n=====\n[back](../README.md)\n[code](../main.go)\n",
            "main.go": "package main\n",
        })
        self.assertEqual((count, links, errors), (2, 6, []))

    def test_reports_missing_files_anchors_and_case(self):
        _, _, errors = self.inspect({
            "README.md": "[missing](gone.md)\n[anchor](guide.md#gone)\n[case](Guide.md)\n",
            "guide.md": "# Present\n",
        })
        self.assertEqual(len(errors), 3)
        self.assertIn("README.md:1:", errors[0])
        self.assertIn("missing heading anchor", errors[1])
        self.assertIn("incorrectly cased path", errors[2])

    def test_ignores_frontmatter_examples_and_external_urls(self):
        _, links, errors = self.inspect({
            "README.md": "---\nexample: '[missing](gone.md)'\n---\n"
                         "```md\n[missing](gone.md)\n```\n"
                         "~~~~md\n[missing](gone.md)\n~~~~\n"
                         "    [missing](gone.md)\n`[missing](gone.md)`\n"
                         "[external](https://example.test/page#unknown)\n"
                         "[email](mailto:maintainer@example.test)\n",
        })
        self.assertEqual((links, errors), (0, []))

    def test_checks_images_and_rejects_links_outside_the_repository(self):
        _, links, errors = self.inspect({
            "README.md": "![image](missing.svg)\n[outside](../private.md)\n",
        })
        self.assertEqual(links, 2)
        self.assertEqual(len(errors), 2)
        self.assertIn("link leaves the repository", errors[1])


if __name__ == "__main__":
    unittest.main()
