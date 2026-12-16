# Browser license inputs

[The notice generator](../scripts/notices.ts) reads licenses from locked packages. These local copies supply the license when a specific package omits its root text.

| Package | Local text | Upstream source |
| --- | --- | --- |
| Astryx Core and Neutral 0.7.26 | [MIT](astryx-0.7.26.LICENSE) | [Astryx license](https://github.com/meta/astryx/blob/v0.7.26/LICENSE) |
| StyleX 0.19.2 | [License](stylex-0.19.2.LICENSE) | [StyleX license](https://github.com/facebook/stylex/blob/0.19.2/LICENSE) |

An unrecognized omission stops the build. Verify the exact upstream version and license before adding a fallback. The generated notices include Material glyphs compiled into local SVGs.

The `full` archive contains `WEBUI_THIRD_PARTY_NOTICES.txt`. The embedded server publishes the same notices at `/ui/THIRD_PARTY_NOTICES.txt`.
