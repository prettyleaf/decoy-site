(() => {
  "use strict";

  const reduceMotion = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;

  // --------------------------------------------------------- setup tabs
  // WAI-ARIA tabs: arrow keys move between ecosystems, Home/End jump.
  document.querySelectorAll("[data-tabs]").forEach((box) => {
    const tabs = Array.from(box.querySelectorAll('[role="tab"]'));
    const panels = tabs.map((t) => document.getElementById(t.getAttribute("aria-controls")));
    const select = (i, focus) => {
      tabs.forEach((t, j) => {
        const on = i === j;
        t.setAttribute("aria-selected", String(on));
        t.tabIndex = on ? 0 : -1;
        panels[j].hidden = !on;
      });
      if (focus) tabs[i].focus();
    };
    tabs.forEach((t, i) => {
      t.addEventListener("click", () => select(i, false));
      t.addEventListener("keydown", (ev) => {
        const last = tabs.length - 1;
        const next = { ArrowRight: i === last ? 0 : i + 1, ArrowLeft: i === 0 ? last : i - 1, Home: 0, End: last }[ev.key];
        if (next === undefined) return;
        ev.preventDefault();
        select(next, true);
      });
    });
  });

  // ---------------------------------------------------------- copy
  document.querySelectorAll("[data-copy]").forEach((btn) => {
    btn.addEventListener("click", () => {
      let target = btn.getAttribute("data-copy");
      if (target === "tabs") {
        const panel = btn.closest("[data-tabs]")?.querySelector('[role="tabpanel"]:not([hidden])');
        target = panel ? "#" + panel.id : "";
      }
      const src = target && document.querySelector(target);
      if (!src || !navigator.clipboard) return;
      const lines = src.getAttribute("data-copy-text") || src.innerText;
      const label = btn.querySelector("span");
      navigator.clipboard.writeText(lines.trim()).then(() => {
        if (!label) return;
        label.textContent = "Copied";
        setTimeout(() => { label.textContent = "Copy"; }, 1500);
      });
    });
  });

  // ---------------------------------------------------- region numbers
  const live = document.querySelector("[data-region]");
  if (live && !reduceMotion && window.fetch) {
    const out = (k) => live.querySelector(`[data-k="${k}"]`);
    const fmt = new Intl.NumberFormat("en-US");
    let misses = 0;
    const refresh = () => {
      if (document.hidden || misses > 4) return;
      fetch("/api/v1/region", { headers: { Accept: "application/json" }, cache: "no-store" })
        .then((r) => (r.ok ? r.json() : Promise.reject(r.status)))
        .then((d) => {
          misses = 0;
          out("rps").textContent = fmt.format(d.requests_per_second);
          out("egress").textContent = (d.egress_mbps / 1000).toFixed(2);
          out("hit").textContent = Number(d.cache_hit_percent).toFixed(1);
          out("ttfb").textContent = d.ttfb_p50_ms;
          const t = new Date(d.now);
          const stamp = live.querySelector("[data-k='at']");
          if (stamp) stamp.textContent = t.toISOString().slice(11, 19) + " UTC";
        })
        .catch(() => { misses += 1; });
    };
    setInterval(refresh, 5000);
    document.addEventListener("visibilitychange", () => { if (!document.hidden) refresh(); });
  }

  // ------------------------------------------------------- mobile menu
  const menu = document.querySelector("[data-menu]");
  if (menu) {
    const links = document.getElementById(menu.getAttribute("aria-controls"));
    menu.addEventListener("click", () => {
      const open = menu.getAttribute("aria-expanded") !== "true";
      menu.setAttribute("aria-expanded", String(open));
      links.classList.toggle("is-open", open);
    });
    document.addEventListener("keydown", (ev) => {
      if (ev.key === "Escape" && menu.getAttribute("aria-expanded") === "true") {
        menu.setAttribute("aria-expanded", "false");
        links.classList.remove("is-open");
        menu.focus();
      }
    });
  }

  // ------------------------------------------------------------ forms
  // Without JavaScript the server re-renders the page with the same answer.
  document.querySelectorAll("form[data-form]").forEach((form) => {
    const status = form.querySelector("[data-form-status]");
    const button = form.querySelector('button[type="submit"]');
    const done = form.parentElement.querySelector("[data-form-done]");

    const clear = () => {
      form.querySelectorAll(".field--error").forEach((f) => f.classList.remove("field--error"));
      form.querySelectorAll(".field__err").forEach((e) => e.remove());
      form.querySelectorAll("[aria-invalid]").forEach((i) => {
        i.removeAttribute("aria-invalid");
        i.removeAttribute("aria-describedby");
      });
      status.textContent = "";
      status.className = "form-status";
    };
    const say = (kind, text) => {
      status.className = `form-status form-status--${kind}`;
      status.textContent = text;
    };

    form.addEventListener("submit", async (ev) => {
      if (!window.fetch) return;
      ev.preventDefault();
      clear();
      button.disabled = true;
      button.setAttribute("aria-busy", "true");
      try {
        const res = await fetch(form.action.split("#")[0], {
          method: "POST",
          body: new URLSearchParams(new FormData(form)),
          headers: { Accept: "application/json" },
          credentials: "same-origin",
        });
        let d = {};
        try { d = await res.json(); } catch { d = { message: "Something went wrong on our side. Try again in a minute." }; }
        if (d.ok) {
          if (done) {
            done.querySelector("[data-form-done-text]").textContent = d.message;
            done.hidden = false;
            form.hidden = true;
            done.focus();
          } else {
            say("ok", d.message);
          }
          return;
        }
        Object.entries(d.fields || {}).forEach(([name, msg]) => {
          const input = form.elements[name];
          if (!input || !input.closest) return;
          const field = input.closest(".field");
          const err = document.createElement("p");
          err.className = "field__err";
          err.id = `${name}-err`;
          err.textContent = msg;
          field.classList.add("field--error");
          field.appendChild(err);
          input.setAttribute("aria-invalid", "true");
          input.setAttribute("aria-describedby", err.id);
        });
        say("error", d.message || "Something went wrong on our side. Try again in a minute.");
        const pw = form.querySelector('input[type="password"]');
        if (pw && res.status === 401) pw.value = "";
        (form.querySelector('[aria-invalid="true"]') || (res.status === 401 ? pw : null))?.focus();
      } catch {
        say("error", "Could not reach the server. Check your connection and try again.");
      } finally {
        button.disabled = false;
        button.removeAttribute("aria-busy");
      }
    });
  });
})();
