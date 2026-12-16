(function () {
  "use strict";

  var reduceMotion = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  // ---------------------------------------------------------------- segments
  // Mirrors segHTML in render.go: pad to the cell count with blank cells and
  // keep the ghost layer one unlit cell per lit one.
  function segParts(value, cells, face) {
    var all = face === "14" ? "~" : "8";
    var v = String(value).toUpperCase();
    var n = v.replace(/[.:]/g, "").length;
    var lit = "", ghost = "";
    for (; n < cells; n++) { lit += "!"; ghost += all; }
    for (var i = 0; i < v.length; i++) {
      var c = v[i];
      if (c === "." || c === ":") { lit += c; ghost += c; }
      else if (c === " ") { lit += "!"; ghost += all; }
      else { lit += c; ghost += all; }
    }
    return { lit: lit, ghost: ghost, text: v.trim() };
  }

  function setSeg(host, value) {
    var seg = host.querySelector(".seg");
    if (!seg) return;
    var face = seg.classList.contains("seg--14") ? "14" : "7";
    var p = segParts(value, parseInt(host.getAttribute("data-cells") || "0", 10), face);
    seg.querySelector(".seg__lit").textContent = p.lit;
    seg.querySelector(".seg__ghost").textContent = p.ghost;
    seg.querySelector(".vh").textContent = p.text;
  }

  // ------------------------------------------------------------- edge panel
  var edge = document.querySelector("[data-edge]");
  if (edge && !reduceMotion && window.fetch) {
    var eps = edge.querySelector('[data-metric="eps"]');
    var p50 = edge.querySelector('[data-metric="p50"]');
    var rej = edge.querySelector('[data-metric="rejected"]');
    var queue = [];
    var failures = 0;

    var poll = function () {
      if (document.hidden) return;
      fetch("/api/v1/edge", { headers: { Accept: "application/json" }, cache: "no-store" })
        .then(function (r) { if (!r.ok) throw new Error(r.status); return r.json(); })
        .then(function (d) {
          failures = 0;
          queue = [d.events_per_second].concat(d.next_seconds || []);
          setSeg(p50, d.accept_p50_ms);
          setSeg(rej, Number(d.rejected_percent).toFixed(2));
        })
        .catch(function () { failures++; });
    };
    var tick = function () {
      if (queue.length) setSeg(eps, queue.shift());
      if (!queue.length && failures < 5) poll();
    };
    poll();
    setInterval(tick, 1000);
    document.addEventListener("visibilitychange", function () { if (!document.hidden) poll(); });
  }

  // ------------------------------------------------------------- mobile nav
  var menu = document.querySelector("[data-menu]");
  if (menu) {
    var nav = document.getElementById(menu.getAttribute("aria-controls"));
    menu.addEventListener("click", function () {
      var open = menu.getAttribute("aria-expanded") !== "true";
      menu.setAttribute("aria-expanded", String(open));
      nav.classList.toggle("is-open", open);
    });
  }

  // ------------------------------------------------------------ copy button
  document.querySelectorAll("[data-copy]").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var src = document.querySelector(btn.getAttribute("data-copy"));
      var label = btn.querySelector("span");
      if (!src || !navigator.clipboard) return;
      navigator.clipboard.writeText(src.innerText.trim()).then(function () {
        label.textContent = "Copied";
        setTimeout(function () { label.textContent = "Copy"; }, 1600);
      });
    });
  });

  // ------------------------------------------------------------------ forms
  // Without JavaScript the server re-renders the page; with it, the same
  // answer arrives as JSON and lands in the same places.
  document.querySelectorAll("form[data-form]").forEach(function (form) {
    var status = form.querySelector("[data-form-status]");
    var button = form.querySelector('button[type="submit"]');
    var done = form.parentNode.querySelector("[data-form-done]");

    function clearErrors() {
      form.querySelectorAll(".field--error").forEach(function (f) { f.classList.remove("field--error"); });
      form.querySelectorAll(".field__err").forEach(function (e) { e.remove(); });
      form.querySelectorAll("[aria-invalid]").forEach(function (i) { i.removeAttribute("aria-invalid"); i.removeAttribute("aria-describedby"); });
    }

    function showStatus(kind, text) {
      status.className = "form-status form-status--" + kind;
      status.textContent = text;
      if (kind === "error") {
        status.classList.remove("is-blinking");
        void status.offsetWidth;
        status.classList.add("is-blinking");
      }
    }

    form.addEventListener("submit", function (ev) {
      if (!window.fetch || !window.URLSearchParams) return;
      ev.preventDefault();
      clearErrors();
      button.disabled = true;
      button.setAttribute("aria-busy", "true");
      var body = new URLSearchParams(new FormData(form));
      fetch(form.getAttribute("action").split("#")[0], {
        method: "POST",
        body: body,
        headers: { Accept: "application/json" },
        credentials: "same-origin"
      })
        .then(function (r) {
          return r.json().then(function (d) { return { status: r.status, data: d }; },
            function () { return { status: r.status, data: { message: "Something went wrong. Try again in a minute." } }; });
        })
        .then(function (res) {
          var d = res.data || {};
          if (d.ok) {
            if (done) {
              done.querySelector("[data-form-done-text]").textContent = d.message;
              done.hidden = false;
              form.hidden = true;
              done.setAttribute("tabindex", "-1");
              done.focus();
            } else {
              showStatus("ok", d.message);
            }
            return;
          }
          var fields = d.fields || {};
          Object.keys(fields).forEach(function (name) {
            var input = form.querySelector('[name="' + name + '"]');
            if (!input) return;
            var field = input.closest(".field");
            var err = document.createElement("p");
            err.className = "field__err";
            err.id = name + "-err";
            err.textContent = fields[name];
            field.classList.add("field--error");
            field.appendChild(err);
            input.setAttribute("aria-invalid", "true");
            input.setAttribute("aria-describedby", err.id);
          });
          showStatus("error", d.message || "Something went wrong. Try again in a minute.");
          var first = form.querySelector('[aria-invalid="true"]');
          if (first) first.focus();
          var pw = form.querySelector('input[type="password"]');
          if (pw && res.status === 401) { pw.value = ""; pw.focus(); }
        })
        .catch(function () {
          showStatus("error", "No connection. Check your network and try again.");
        })
        .then(function () {
          button.disabled = false;
          button.removeAttribute("aria-busy");
        });
    });
  });
})();
