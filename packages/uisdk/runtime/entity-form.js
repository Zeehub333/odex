class UISDKFormField extends HTMLElement {
  connectedCallback() {
    this.classList.add("uisdk-form-field");
    const ensureRequiredMarker = () => {
      const label = this.querySelector(".uisdk-field-label");
      if (!label) return;
      let star = label.querySelector(".uisdk-required-marker");
      if (this.hasAttribute("required") && !star) {
        star = document.createElement("span");
        star.className = "uisdk-required-marker";
        star.setAttribute("aria-hidden", "true");
        star.textContent = "*";
        label.append(star);
      } else if (!this.hasAttribute("required") && star) {
        star.remove();
      }
    };
    if (!this.querySelector(".uisdk-field-label")) {
      const label = document.createElement("label");
      label.className = "uisdk-field-label";
      label.textContent = this.getAttribute("label") || "";
      this.prepend(label);
    }
    ensureRequiredMarker();
    this._requiredObserver = new MutationObserver(ensureRequiredMarker);
    this._requiredObserver.observe(this, { attributes: true, attributeFilter: ["required"] });
  }
}

class UISDKTextInput extends HTMLElement {
  connectedCallback() {
    if (this.querySelector("input")) return;
    const input = document.createElement("input");
    input.className = `uisdk-control ${this.getAttribute("className") || ""}`.trim();
    input.type = this.getAttribute("input-type") || "text";
    input.value = this._value ?? this.getAttribute("value") ?? "";
    input.placeholder = this.getAttribute("placeholder") || "";
    input.required = this.hasAttribute("required");
    input.readOnly = this.hasAttribute("readonly");
    input.dir = this.getAttribute("dir") || "auto";
    input.id = this.getAttribute("control-id") || "";
    input.pattern = this.getAttribute("pattern") || "";
    const maxLength = Number(this.getAttribute("maxlength") || 0);
    if (maxLength > 0) input.maxLength = maxLength;
    input.autocomplete = this.getAttribute("autocomplete") || "";
    this.replaceChildren(input);
  }
  get value() { return this.querySelector("input")?.value ?? ""; }
  set value(value) { this._value = value ?? ""; const input = this.querySelector("input"); if (input) input.value = this._value; }
  get required() { return this.querySelector("input")?.required ?? false; }
  set required(value) { const input = this.querySelector("input"); if (input) input.required = Boolean(value); }
  get validity() { return this.querySelector("input")?.validity; }
  reportValidity() { return this.querySelector("input")?.reportValidity() ?? true; }
}

class UISDKSelect extends HTMLElement {
  static get observedAttributes() { return ["value"]; }
  connectedCallback() {
    this._searchable = this.getAttribute("searchable") !== "false";
    this.render();
  }
  attributeChangedCallback(name, oldValue, newValue) {
    if (name === "value" && oldValue !== newValue) this.render();
  }
  set options(value) {
    this._options = value;
    this.render();
  }
  set localizedOptions(value) {
    this._localizedOptions = value;
    this.render();
  }
  get value() { return this.querySelector("select")?.value ?? ""; }
  set value(value) {
    this._value = value ?? "";
    const select = this.querySelector("select");
    if (select) {
      select.value = this._value;
      this.syncSearchLabel();
    }
  }
  render() {
    if (!this.isConnected) return;
    if (!this.querySelector("select")) {
      const wrapper = document.createElement("div");
      wrapper.className = "uisdk-searchable-select";

      const search = document.createElement("input");
      search.type = "text";
      search.className = "uisdk-control";
      search.placeholder = this.getAttribute("placeholder") || "بحث";
      search.setAttribute("aria-autocomplete", "list");
      search.setAttribute("aria-expanded", "false");

      const menu = document.createElement("div");
      menu.className = "uisdk-menu";
      menu.setAttribute("role", "listbox");
      menu.hidden = true;

      const select = document.createElement("select");
      select.className = "uisdk-control";
      select.id = this.getAttribute("control-id") || "";
      select.required = this.hasAttribute("required");
      select.hidden = true;

      wrapper.append(search, menu, select);
      this.replaceChildren(wrapper);

      search.addEventListener("focus", () => {
        search.dataset.selectedLabel = search.value;
        search.value = "";
        search.setAttribute("aria-expanded", "true");
        menu.hidden = false;
        this.renderMenu();
      });
      search.addEventListener("input", () => this.renderMenu());
      search.addEventListener("keydown", (event) => {
        if (event.key === "Escape") {
          menu.hidden = true;
          search.setAttribute("aria-expanded", "false");
        }
        if (event.key === "ArrowDown") {
          menu.hidden = false;
          search.setAttribute("aria-expanded", "true");
          menu.querySelector("button")?.focus();
        }
      });
      search.addEventListener("blur", () => {
        window.setTimeout(() => {
          if (this.contains(document.activeElement)) return;
          menu.hidden = true;
          search.setAttribute("aria-expanded", "false");
          this.syncSearchLabel();
        }, 120);
      });
    }

    const select = this.querySelector("select");
    if (!select) return;
    const rawOptions = this._localizedOptions
      ? this._localizedOptions.map((item) => [
          item.value,
          item.labelKey
            ? (this.ownerDocument.defaultView?.UISDKTranslate?.(item.labelKey, item.context) ?? item.label ?? item.labelKey)
            : (item.label ?? item.value),
        ])
      : this._options;
    if (!rawOptions) return;
    const current = this._value ?? this.getAttribute("value") ?? "";
    select.replaceChildren();
    for (const [optionValue, label] of rawOptions) {
      const option = document.createElement("option");
      option.value = String(optionValue);
      option.textContent = String(label);
      select.append(option);
    }
    select.value = current;
    this.syncSearchLabel();
    this.renderMenu();
  }
  normalizeText(value) {
    return String(value)
      .normalize("NFKD")
      .replace(/[\u064B-\u065F\u0670]/g, "")
      .replace(/[أإآ]/g, "ا")
      .replace(/ة/g, "ه")
      .trim()
      .toLocaleLowerCase();
  }
  syncSearchLabel() {
    const select = this.querySelector("select");
    const search = this.querySelector("input");
    if (!select || !search) return;
    const selectedOption = [...select.options].find((option) => option.value === select.value);
    if (selectedOption) search.value = selectedOption.textContent || "";
  }
  renderMenu() {
    const select = this.querySelector("select");
    const search = this.querySelector("input");
    const menu = this.querySelector(".uisdk-menu");
    if (!select || !search || !menu) return;
    const query = this.normalizeText(search.value);
    const options = this._localizedOptions
      ? this._localizedOptions.map((item) => [
          item.value,
          item.labelKey
            ? (this.ownerDocument.defaultView?.UISDKTranslate?.(item.labelKey, item.context) ?? item.label ?? item.labelKey)
            : (item.label ?? item.value),
        ])
      : (this._options || []);
    menu.replaceChildren();
    let matched = 0;
    for (const [optionValue, label] of options) {
      if (query && !this.normalizeText(label).includes(query)) continue;
      matched++;
      const button = document.createElement("button");
      button.type = "button";
      button.className = "uisdk-option";
      button.setAttribute("role", "option");
      button.setAttribute("aria-selected", String(String(optionValue) === select.value));
      button.textContent = String(label);
      button.addEventListener("click", () => {
        select.value = String(optionValue);
        this._value = String(optionValue);
        search.value = String(label);
        menu.hidden = true;
        search.setAttribute("aria-expanded", "false");
        select.dispatchEvent(new Event("change", { bubbles: true }));
        search.dispatchEvent(new Event("change", { bubbles: true }));
      });
      menu.append(button);
    }
    if (matched === 0) {
      const empty = document.createElement("div");
      empty.className = "uisdk-option";
      empty.setAttribute("aria-disabled", "true");
      empty.textContent = "—";
      menu.append(empty);
    }
  }
  reportValidity() { return this.querySelector("select")?.reportValidity() ?? true; }
}

class UISDKCheckbox extends HTMLElement {
  connectedCallback() {
    if (this.querySelector("input")) return;
    const input = document.createElement("input");
    input.type = "checkbox";
    input.className = "uisdk-checkbox-control";
    input.checked = this._checked ?? this.hasAttribute("checked");
    input.id = this.getAttribute("control-id") || "";
    this.replaceChildren(input);
  }
  get checked() { return this.querySelector("input")?.checked ?? false; }
  set checked(value) { this._checked = Boolean(value); const input = this.querySelector("input"); if (input) input.checked = this._checked; }
  get value() { return this.checked; }
}

class UISDKTextArea extends HTMLElement {
  connectedCallback() {
    if (this.querySelector("textarea")) return;
    const textarea = document.createElement("textarea");
    textarea.className = "uisdk-control";
    textarea.value = this._value ?? this.getAttribute("value") ?? "";
    textarea.placeholder = this.getAttribute("placeholder") || "";
    textarea.readOnly = this.hasAttribute("readonly");
    textarea.dir = this.getAttribute("dir") || "ltr";
    textarea.spellcheck = this.hasAttribute("spellcheck");
    textarea.id = this.getAttribute("control-id") || "";
    textarea.style.minHeight = this.getAttribute("height") || "110px";
    this.replaceChildren(textarea);
  }
  get value() { return this.querySelector("textarea")?.value ?? ""; }
  set value(value) { this._value = value ?? ""; const textarea = this.querySelector("textarea"); if (textarea) textarea.value = this._value; }
  get readOnly() { return this.querySelector("textarea")?.readOnly ?? false; }
  set readOnly(value) { const textarea = this.querySelector("textarea"); if (textarea) textarea.readOnly = Boolean(value); }
}

class UISDKButton extends HTMLElement {
  connectedCallback() {
    if (this.querySelector("button")) return;
    const button = document.createElement("button");
    const kind = this.getAttribute("kind") || "secondary";
    button.className = kind === "primary" ? "uisdk-primary-button" : "uisdk-secondary-button";
    button.type = this.getAttribute("button-type") || "button";
    button.disabled = this.hasAttribute("disabled");
    button.textContent = this.getAttribute("label") || "";
    button.id = this.getAttribute("control-id") || "";
    this.replaceChildren(button);
  }
  get disabled() { return this.querySelector("button")?.disabled ?? false; }
  set disabled(value) { const button = this.querySelector("button"); if (button) button.disabled = Boolean(value); }
  click() { this.querySelector("button")?.click(); }
}

class UISDKLayoutShell extends HTMLElement {
  static get observedAttributes() { return ["dir", "sidebar-collapsed", "sidebar-width", "header-height", "status-height", "persist-key"]; }

  connectedCallback() {
    this.classList.add("uisdk-layout-shell");
    this.applyConfig();
  }

  attributeChangedCallback() {
    this.applyConfig();
  }

  applyConfig() {
    if (!this.isConnected) return;
    const dir = this.getAttribute("dir") === "ltr" ? "ltr" : "rtl";
    if (this.getAttribute("dir") !== dir) this.setAttribute("dir", dir);
    let collapsed = this.getAttribute("sidebar-collapsed") === "true";
    const persistKey = this.getAttribute("persist-key");
    if (persistKey) {
      try {
        const stored = localStorage.getItem(persistKey);
        if (stored === "true" || stored === "false") collapsed = stored === "true";
      } catch {}
    }
    this.dataset.sidebarCollapsed = collapsed ? "true" : "false";
    this.style.setProperty("--uisdk-layout-header", `${Number(this.getAttribute("header-height") || 72)}px`);
    const hasSidebar = Boolean(this.querySelector(":scope > aside, :scope > .uisdk-layout-sidebar"));
    this.style.setProperty("--uisdk-layout-sidebar", !hasSidebar || collapsed ? "0px" : `${Number(this.getAttribute("sidebar-width") || 280)}px`);
    this.style.setProperty("--uisdk-layout-status", `${Number(this.getAttribute("status-height") || 32)}px`);
  }

  setSidebarCollapsed(collapsed) {
    this.setAttribute("sidebar-collapsed", collapsed ? "true" : "false");
    const persistKey = this.getAttribute("persist-key");
    if (persistKey) {
      try { localStorage.setItem(persistKey, collapsed ? "true" : "false"); } catch {}
    }
  }

  toggleSidebar() {
    this.setSidebarCollapsed(this.dataset.sidebarCollapsed !== "true");
  }
}

customElements.define("uisdk-form-field", UISDKFormField);
customElements.define("uisdk-text-input", UISDKTextInput);
customElements.define("uisdk-select", UISDKSelect);
customElements.define("uisdk-checkbox", UISDKCheckbox);
customElements.define("uisdk-text-area", UISDKTextArea);
customElements.define("uisdk-button", UISDKButton);
customElements.define("uisdk-layout-shell", UISDKLayoutShell);
