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

  const safeNumber = (value, max = 1000000000) => {
    const number = Number(value);
    return Number.isFinite(number) ? Math.min(max, Math.max(0, number)) : 0;
  };

  const formatDate = value => {
    if (typeof value !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return "–";
    const date = new Date(value + "T00:00:00");
    if (Number.isNaN(date.getTime()) || date.toISOString().slice(0, 10) !== value) return "–";
    return date.toLocaleDateString("de-DE");
  };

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
    const requestedVat = Number(data.vat || 19);
    const vatRate = [0, 7, 19].includes(requestedVat) ? requestedVat : 19;
    const items = readItems();
    const net = items.reduce((sum, item) => sum + safeNumber(item.quantity, 1000000) * safeNumber(item.price), 0);
    const tax = net * vatRate / 100;
    $("p-company").textContent = data.company || "Dein Betrieb";
    $("p-company-meta").textContent = [data.owner, data.companyAddress, data.email, data.phone].filter(Boolean).join(" · ") || "Deine Kontaktdaten";
    $("p-customer").textContent = data.customer || "Kundenname";
    $("p-customer-address").textContent = [data.customerAddress, data.customerEmail].filter(Boolean).join(" · ") || "Kundenadresse";
    $("p-number").textContent = data.offerNumber || "ENTWURF";
    $("p-date").textContent = new Date().toLocaleDateString("de-DE");
    $("p-valid").textContent = formatDate(data.validUntil);
    $("p-vat-rate").textContent = vatRate;
    $("p-net").textContent = currency.format(net);
    $("p-tax").textContent = currency.format(tax);
    $("p-total").textContent = currency.format(net + tax);
    $("p-notes").textContent = data.notes || "Vielen Dank für deine Anfrage. Wir freuen uns auf die Zusammenarbeit.";
    $("p-footer").textContent = [data.company, data.email, data.phone].filter(Boolean).join(" · ") || "Dein Betrieb · Kontaktdaten";
    $("p-items").innerHTML = items.map(item => {
      const q = safeNumber(item.quantity, 1000000), p = safeNumber(item.price);
      return '<div class="preview-item"><span>' + escapeHTML(item.description || "Leistung") + '</span><span>' + q.toLocaleString("de-DE") + '</span><span>' + currency.format(p) + '</span><span>' + currency.format(q * p) + '</span></div>';
    }).join("") || '<div class="preview-item"><span>Leistung</span><span>0</span><span>0,00 €</span><span>0,00 €</span></div>';
  }

  function snapshot() { return { fields: fields(), items: readItems(), updatedAt: new Date().toISOString() }; }
  function getSaved() {
    try {
      const value = JSON.parse(localStorage.getItem("angebotspilot.drafts") || "[]");
      return Array.isArray(value) ? value.filter(draft => draft && typeof draft === "object" && draft.fields && typeof draft.fields === "object" && Array.isArray(draft.items)).slice(0, 30) : [];
    } catch { return []; }
  }
  function storeSaved(list) {
    try {
      localStorage.setItem("angebotspilot.drafts", JSON.stringify(list.slice(0, 30)));
      return true;
    } catch {
      $("save-status").textContent = "Speichern nicht möglich: Der Browserspeicher ist voll oder gesperrt. Exportiere ein Backup oder prüfe die Browser-Einstellungen.";
      return false;
    }
  }
  function refreshSaved() {
    const list = getSaved();
    if (!list.length) { savedList.innerHTML = '<p class="muted">Noch keine gespeicherten Entwürfe.</p>'; return; }
    savedList.innerHTML = list.map((draft, index) => {
      const name = draft.fields.customer || draft.fields.offerNumber || "Unbenannter Entwurf";
      const parsedDate = new Date(draft.updatedAt);
      const date = Number.isNaN(parsedDate.getTime()) ? "Datum unbekannt" : parsedDate.toLocaleString("de-DE");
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

  function downloadBackup() {
    const payload = { app: "AngebotsPilot", version: 1, exportedAt: new Date().toISOString(), drafts: getSaved() };
    const blob = new Blob([JSON.stringify(payload, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "angebotspilot-backup-" + new Date().toISOString().slice(0, 10) + ".json";
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
  function validateBackup(data) {
    if (!data || data.app !== "AngebotsPilot" || data.version !== 1 || !Array.isArray(data.drafts)) throw new Error("Ungültige Backup-Datei.");
    return data.drafts.slice(0, 30).filter(draft => {
      if (!draft || typeof draft !== "object" || !draft.fields || typeof draft.fields !== "object" || !Array.isArray(draft.items)) return false;
      if (draft.items.length > 100) return false;
      return draft.items.every(item => item && typeof item === "object");
    }).map(draft => ({
      fields: Object.fromEntries(Object.entries(draft.fields).filter(([key, value]) => typeof key === "string" && typeof value === "string").slice(0, 30)),
      items: draft.items.map(item => ({
        description: String(item.description || "").slice(0, 500),
        quantity: String(item.quantity ?? "1").slice(0, 30),
        price: String(item.price || "").slice(0, 30)
      })),
      updatedAt: typeof draft.updatedAt === "string" ? draft.updatedAt : new Date().toISOString()
    }));
  }
  $("export-backup").addEventListener("click", downloadBackup);
  $("import-backup").addEventListener("change", async event => {
    const file = event.target.files && event.target.files[0];
    if (!file) return;
    try {
      if (file.size > 2 * 1024 * 1024) throw new Error("Die Backup-Datei ist zu groß (max. 2 MB).");
      const data = JSON.parse(await file.text());
      const imported = validateBackup(data);
      if (!storeSaved([...imported, ...getSaved()].slice(0, 30))) return;
      refreshSaved();
      $("save-status").textContent = imported.length + " Entwürfe importiert.";
    } catch (error) {
      $("save-status").textContent = error.message || "Import fehlgeschlagen.";
    } finally {
      event.target.value = "";
    }
  });

  $("add-item").addEventListener("click", () => addItem());
  $("add-catalog-item").addEventListener("click", () => {
    const description = $("service-catalog").value;
    if (description) addItem({ description, quantity: "1", price: "" });
  });
  $("save").addEventListener("click", () => {
    const list = getSaved();
    list.unshift(snapshot());
    if (storeSaved(list.slice(0, 30))) {
      $("save-status").textContent = "Entwurf auf diesem Gerät gespeichert.";
      refreshSaved();
    }
  });
  $("print").addEventListener("click", () => window.print());
  $("refresh-saved").addEventListener("click", refreshSaved);
  savedList.addEventListener("click", event => {
    const load = event.target.closest("[data-load]");
    const del = event.target.closest("[data-delete]");
    if (load) loadDraft(getSaved()[Number(load.dataset.load)]);
    if (del) { const list = getSaved(); list.splice(Number(del.dataset.delete), 1); if (storeSaved(list)) refreshSaved(); }
  });
  form.addEventListener("input", updatePreview);
  form.addEventListener("reset", () => setTimeout(() => { itemsEl.innerHTML = ""; addItem(); $("save-status").textContent = ""; updatePreview(); }, 0));
  addItem({ description: "Arbeitsleistung", quantity: "1", price: "" });
  $("p-date").textContent = new Date().toLocaleDateString("de-DE");
  refreshSaved();
  updatePreview();
  if ("serviceWorker" in navigator && location.protocol.startsWith("http")) {
    navigator.serviceWorker.register("./sw.js").catch(() => {});
  }
})();
