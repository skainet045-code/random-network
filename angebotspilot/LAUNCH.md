# Launch checklist

## Publish the free prototype

1. Open the repository settings on GitHub.
2. Open **Pages**.
3. Under **Build and deployment**, set **Source** to **GitHub Actions**.
4. Open the **Actions** tab and select **Deploy AngebotsPilot**.
5. If the workflow has not started automatically, choose **Run workflow** and select branch `angebotspilot-mvp`.
6. When the run succeeds, the public app address should be:
   `https://skainet045-code.github.io/random-network/`

The first deployment may take a few minutes. The app is static; it does not need a server or API key.

## Find the first testers without paying for ads

- Make a short list of 10 publicly listed local trade businesses.
- Contact them individually and politely; do not mass-message or scrape personal data.
- Explain that the prototype is free and ask for five minutes of feedback.
- Never upload real customer information during testing.
- Ask what feature would save them time and whether they would pay for that improvement.

## A realistic first offer

After a business has tested the free tool, you can offer a one-time customization service (company details, standard work items, layout and instructions). Agree on the price and scope first. Do not claim that the generated document is legally or tax compliant.

## Be honest about the current state

This is an early prototype. It has not yet been validated with paying customers, and it has no users or revenue by default. Your first milestone is feedback from real tradespeople, then one paying customer.

## GitHub Pages deployment

The deployment workflow runs on pushes to `main` that change this app or its workflow. Check the repository's Actions tab for the deployment result. The public address is `https://skainet045-code.github.io/random-network/` once a deployment succeeds. Do not treat the address as live until the latest Pages deployment is green and the page opens in a browser.
