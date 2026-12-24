# Certificate editor

The admin certificate page now opens a visual editor on demand. New certificates
use layout version 1. Old certificates retain their original PDF until explicitly
saved in the editor. The original issue number and creation timestamp are retained.

The existing Go PDF renderer remains authoritative. Its new editor geometry
provides the exact background, QR artwork, fixed lines, font metrics and safe
regions for browser preview. A debounced layout endpoint returns the same
geometry used for PDF export. The browser mirrors the algorithm for synchronous
feedback. The actual PDF uses the original embedded brand fonts.

Each editable block has an independent requested font scale and position inside
a safe region. Automatic fitting prevents overlap with fixed elements. Drafts
are stored explicitly in browser session storage; they do not issue certificates.

## Verification before deployment

- Run backend gofmt, go vet, go build and go test.
- Run frontend lint, format check, unit tests and Nuxt build.
- Compare preview and exported PDF using short and long Cyrillic names, explicit
  line breaks, all four certificate types, edited issue dates, and old certificates.
- Test touch dragging, resizing, scrolling and editor controls on iOS and Android.
- Apply migration 00069 before using the updated API.
- Verify old PDF output remains unchanged for layout version zero.
- Confirm QR codes scan on an actual 10 × 15 cm print.

The optional expiration date is not introduced: the current certificate model
does not define expiration semantics. The issue date is fully editable within
existing server rules, including retaining the date of older certificates.
