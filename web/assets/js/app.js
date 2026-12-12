// Small helpers on top of htmx. Every page works without them.
(function () {
  // − / + buttons next to number inputs
  document.addEventListener('click', function (e) {
    var b = e.target.closest('[data-step]');
    if (!b) return;
    e.preventDefault();
    var input = b.parentNode.querySelector('input[type=number]');
    if (!input) return;
    if (b.dataset.step === '1') input.stepUp(); else input.stepDown();
    input.dispatchEvent(new Event('change', { bubbles: true }));
  });

  // links with data-close inside the dialog close it instead of navigating
  document.addEventListener('click', function (e) {
    var a = e.target.closest('[data-close]');
    var dialog = a && a.closest('dialog');
    if (!dialog) return;
    e.preventDefault();
    dialog.close();
  });

  // open the dialog once htmx has loaded something into it
  document.addEventListener('htmx:afterSwap', function (e) {
    if (e.detail.target && e.detail.target.id === 'dialog-body') {
      var d = document.getElementById('dialog');
      if (d && !d.open) d.showModal();
    }
  });
})();

// level list filter: free text and status, on the client
(function () {
  function apply(list) {
    var input = list.querySelector('[data-level-filter]');
    var q = input ? input.value.trim().toLowerCase() : '';
    var on = list.querySelector('[data-level-status].on');
    var status = on ? on.dataset.levelStatus : '';
    var shown = 0;
    list.querySelectorAll('.level-link').forEach(function (a) {
      var ok = (!q || a.dataset.search.toLowerCase().indexOf(q) >= 0) &&
        (!status || (status === 'issues' ? a.dataset.issues !== '0' : a.dataset.status === status));
      a.hidden = !ok;
      if (ok) shown++;
    });
    var none = list.querySelector('[data-level-none]');
    if (none) none.hidden = shown > 0;
  }
  document.addEventListener('input', function (e) {
    if (e.target.matches('[data-level-filter]')) apply(e.target.closest('[data-levels]'));
  });
  document.addEventListener('click', function (e) {
    var b = e.target.closest('[data-level-status]');
    if (!b) return;
    var list = b.closest('[data-levels]');
    list.querySelectorAll('[data-level-status]').forEach(function (x) { x.classList.toggle('on', x === b); });
    apply(list);
  });
})();
