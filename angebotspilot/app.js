(() => {
  const form = document.querySelector("#offer-form");
  const itemsEl = document.querySelector("#items");
  const savedList = document.querySelector("#saved-list");
  const currency = new Intl.NumberFormat("de-DE", { style: "currency", currency: "EUR" });
  const $ = (id) => document.getElementById(id);
  const fields = () => Object.fromEntries(new FormData(form).entries());
  const readItems = () => [...itemsEl.querySelectorAll(".item-row")].map(row => ({
    description: row.querySelector("[data-field=description]").value,
    quantity: row.querySelector("[data-field=quantity]").value,
    price: row.querySelector("[data-field=price]").value
  }));
  const escapeHTML = value => String(value ?? "").replace(/[&<>"']/g, c => ({ "&":"&amp;", "<":"&lt;", ">":"&gt;", '"':"&quot;", "'":"&#39;" }[c]));

  function addItem(item = {}) {
    const row = document.createElement("div");
    row.className = "item-row";
    row.innerHTML = '<input data-field="description" aria-label="Beschreibung" placeholder="z. B. Montagearbeiten"><input data-field="quantity" aria-label="Menge" type="number" min="0" step="0.01" value="1"><input data-field="price" aria-label="Einzelpreis in Euro" type="number" min="0" step="0.01" placeholder="0,00"><button class="remove-item" type="button" aria-label="Position entfernen">×</button>';
    row.querySelector('[data-field="description"]').value = item.description || "";
    row.querySelector('[data-field="quantity"]').value = item.quantity ?? "1";
    row.querySelector('[data-field="price"]').value = item.price || "";
    row.addEventListener("input", updatePreview);
    row.querySelector(".remove-item").addEventListener("click", () => { row.remove(); if (!itemsEl.children.length) addItem(); updatePreview(); });
    itemsEl.append(row);
    updatePreview();
  }

  function updatePreview() {
    const data = fields();
    const vatRate = Number(data.vat || 19);
    const items = readItems();
    const net = items.reduce((sum, item) => sum + Math.max(0, Number(item.quantity) || 0) * Math.max(0, Number(item.price) || 0), 0);
    const tax = net * vatRate / 100;
    $("p-company").textContent = data.company || "Dein Betrieb";
    $("p-company-meta").textContent = [data.owner, data.companyAddress, data.email, data.phone].filter(Boolean).join(" · ") || "Deine Kontaktdaten";
    $("p-customer").textContent = data.customer || "Kundenname";
    $("p-customer-address").textContent = [data.customerAddress, data.customerEmail].filter(Boolean).join(" · ") || "Kundenadresse";
    $("p-number").textContent = data.offerNumber || "ENTWURF";
    $("p-date").textContent = new Date().toLocaleDateString("de-DE");
    $("p-valid").textContent = data.validUntil ? new Date(data.validUntil + "T00:00:00").toLocaleDateString("de-DE") : "–";
    $("p-vat-rate").textContent = vatRate;
    $("p-net").textContent = currency.format(net);
    $("p-tax").textContent = currency.format(tax);
    $("p-total").textContent = currency.format(net + tax);
    $("p-notes").textContent = data.notes || "Vielen Dank für deine Anfrage. Wir freuen uns auf die Zusammenarbeit.";
    $("p-footer").textContent = [data.company, data.email, data.phone].filter(Boolean).join(" · ") || "Dein Betrieb · Kontaktdaten";
    $("p-items").innerHTML = items.map(item => {
      const q = Math.max(0, Number(item.quantity) || 0), p = Math.max(0, Number(item.price) || 0);
      return '<div class="preview-item"><span>' + escapeHTML(item.description || "Leistung") + '</span><span>' + q.toLocaleString("de-DE") + '</span><span>' + currency.format(p) + '</span><span>' + currency.format(q * p) + '</span></div>';
    }).join("") || '<div class="preview-item"><span>Leistung</span><span>0</span><span>0,00 €</span><span>0,00 €</span></div>';
  }

  function snapshot() { return { fields: fields(), items: readItems(), updatedAt: new Date().toISOString() }; }
  function getSaved() { try { return JSON.parse(localStorage.getItem("angebotspilot.drafts") || "[]"); } catch { return []; } }
  function storeSaved(list) { localStorage.setItem("angebotspilot.drafts", JSON.stringify(list)); }
  function refreshSaved() {
    const list = getSaved();
    if (!list.length) { savedList.innerHTML = '<p class="muted">Noch keine gespeicherten Entwürfe.</p>'; return; }
    savedList.innerHTML = list.map((draft, index) => {
      const name = draft.fields.customer || draft.fields.offerNumber || "Unbenannter Entwurf";
      const date = new Date(draft.updatedAt).toLocaleString("de-DE");
      return '<div class="saved-entry"><div><strong>' + escapeHTML(name) + '</strong><small>' + escapeHTML(date) + '</small></div><div class="saved-entry-actions"><button class="button secondary" data-load="' + index + '">Öffnen</button><button class="button secondary" data-delete="' + index + '" aria-label="Entwurf löschen">Löschen</button></div></div>';
    }).join("");
  }
  function loadDraft(draft) {
    for (const [key, value] of Object.entries(draft.fields || {})) {
      const field = form.elements.namedItem(key);
      if (field) field.value = value;
    }
    itemsEl.innerHTML = "";
    (draft.items || []).forEach(addItem);
    if (!itemsEl.children.length) addItem();
    updatePreview();
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  $("add-item").addEventListener("click", () => addItem());
  $("save").addEventListener("click", () => {
    const list = getSaved();
    list.unshift(snapshot());
    storeSaved(list.slice(0, 30));
    $("save-status").textContent = "Entwurf auf diesem Gerät gespeichert.";
    refreshSaved();
  });
  $("print").addEventListener("click", () => window.print());
  $("refresh-saved").addEventListener("click", refreshSaved);
  savedList.addEventListener("click", event => {
    const load = event.target.closest("[data-load]");
    const del = event.target.closest("[data-delete]");
    if (load) loadDraft(getSaved()[Number(load.dataset.load)]);
    if (del) { const list = getSaved(); list.splice(Number(del.dataset.delete), 1); storeSaved(list); refreshSaved(); }
  });
  form.addEventListener("input", updatePreview);
  form.addEventListener("reset", () => setTimeout(() => { itemsEl.innerHTML = ""; addItem(); $("save-status").textContent = ""; updatePreview(); }, 0));
  addItem({ description: "Arbeitsleistung", quantity: "1", price: "" });
  $("p-date").textContent = new Date().toLocaleDateString("de-DE");
  refreshSaved();
  updatePreview();
})();
