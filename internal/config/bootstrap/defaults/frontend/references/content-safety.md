# Browser trust boundaries and XSS prevention
<!-- keywords: CSP Trusted Types sanitization CSRF cookies clipboard permissions -->
<!-- uses: Markdown previews clipboard uploads -->

Trace untrusted input from network, URL, file, clipboard or model reply to its final sink. Prefer text bindings. For rich content, restrict supported markup and URL schemes and sanitize using the project's maintained sanitizer after transformations that can introduce markup.

- Parse links against a known base and enforce the allowed protocol and destination for the action. Isolate active previews from the application's authenticated origin. Validate file sizes and formats again at the service boundary.
- Use a restrictive Content Security Policy (CSP) as defense in depth. Where supported, [Trusted Types](https://developer.mozilla.org/en-US/docs/Web/API/Trusted_Types_API) can constrain covered injection sinks. Centralize policy creation around the sanitizer. Keep the safe rendering path working without enforcement.
- Coordinate cookie scope, Secure, HttpOnly and SameSite with the server. For cookie-authenticated mutations use the application's server-verified CSRF defenses. Do not put secrets in links, analytics or client diagnostics.
- Request clipboard or file access on the user's action. Handle denial and unavailable APIs with manual input. Preview what will be shared and release object URLs on replacement or close.

Example — Render a Markdown reply as text while streaming if partial syntax cannot be processed safely. Apply the same link and HTML policy to the final rendering, cached history and export preview. Test ordinary formatting, a disallowed destination and denied permissions.
