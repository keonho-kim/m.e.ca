# Korean typography and mixed scripts
<!-- keywords: Hangul Latin multilingual CJK RTL line breaking font fallback numbers -->
<!-- uses: localization Korean multilingual editorial -->

Set a test line with a real Korean title, a Latin product name, a price, punctuation and a long identifier. Check the loaded fonts and fallback faces at narrow and wide measures. Compare perceived weight, baseline, numeral height and line box clipping before changing tracking.

On the web, compare a fallback stack with similar metrics and a readable base line height. For critical mixed text, try `font-size-adjust: from-font` to align Latin x-height. Check Hangul glyphs separately. Under `@supports not (font-size-adjust: from-font)`, tune fallback size or line height if needed. Verify both paths with the web font blocked.

## Choose breaks by content

- Keep short Korean headings in natural word groups where space allows. In prose, compare word and syllable breaks at the actual measure. Apply local keep-all behavior only when it improves reading. Permit emergency wrapping for unbroken identifiers.
- Keep closing punctuation with the preceding phrase and avoid leaving an opening bracket at line end. Keep a number and its short unit together where they fit. Avoid forced breaks tied to a single screen width. See [Korean layout requirements](https://www.w3.org/International/klreq/).
- Use aligned tabular figures in comparable numeric columns. Make currency, scale and sign clear. In prose, allow the surrounding type rhythm to govern.
- Apply the correct language and base direction. Isolate mixed-direction IDs inside RTL labels. Use logical start and end spacing. Preserve the reading direction of numbers and code.

## Check the narrow case

For a panel showing a long report name and a change amount, move the amount to a second aligned row before compressing the label or shrinking text. Check enlarged text, missing fonts and late font swaps. Make sure punctuation, minus signs and focus outlines remain visible. For adjacent images or side notes follow [reflow](reflow.md).
