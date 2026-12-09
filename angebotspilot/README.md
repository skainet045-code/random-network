# AngebotsPilot

A free, German-language offer-drafting tool for small trades businesses (Handwerk).

## Features

- Create a simple offer draft with business and customer details.
- Add/remove line items, use a small catalogue of generic service descriptions, and calculate net, VAT and gross totals.
- Print the offer or save it as PDF using the browser's print dialog.
- Save and reopen up to 30 drafts in the current browser.\n- Export and import a JSON backup of saved drafts.\n- Cache the app shell for offline use after the first successful visit (supported browsers).
- No account, server, external API, analytics, or paid service required.

## Run locally

Open `index.html` in a modern browser. No build step or dependencies are required.

## Privacy

All draft data stays in the browser's local storage on the device. It is not uploaded. Anyone with access to the same browser profile may be able to view saved drafts. Exported backup files contain customer information and are not encrypted. Store them securely, use a private device, and clear drafts when appropriate. Offline support requires an initial successful visit while online.

## Important limitations

This is an early MVP for preparing **offer drafts**, not accounting software and not a legally or tax-certified document generator. It does not validate tax treatment, mandatory legal information, consumer cancellation rights, contract terms, or industry-specific rules. Users must review every document before sending it. Do not rely on the tool as legal, tax, or accounting advice.

The VAT selector is a simple arithmetic setting, not a recommendation about which rate applies.

## Roadmap

- Test with real German tradespeople and improve the workflow based on feedback.
- Add optional company templates and reusable service catalogues.
- Consider a paid hosted version only after validating demand and identifying a sustainable, privacy-conscious hosting model.

## Cost

The app itself can be run and hosted as static files without a paid backend. A public deployment still requires enabling a static hosting provider such as GitHub Pages; availability and account limits depend on GitHub's current terms.
