# Manual test checklist

Run the app from GitHub Pages or a local static web server. Service workers do not work reliably from a `file://` URL.

- [ ] Add two line items and verify net, VAT and gross totals.
- [ ] Enter special characters in customer and service names; they should display as text.
- [ ] Save a draft, reload the page, and reopen it.
- [ ] Export a backup, clear a test draft, import the backup and confirm it returns.
- [ ] Try importing an invalid JSON file; the app should show an error without replacing saved drafts.
- [ ] Print and use the browser's Save as PDF option.
- [ ] Load the app once online, then test offline mode in a supported browser.
- [ ] Test on a narrow mobile screen.

Do not test with real customer personal data until the privacy and security requirements for the intended use have been reviewed.
