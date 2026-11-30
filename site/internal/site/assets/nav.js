(function () {
  'use strict';
  var groups = Array.prototype.slice.call(document.querySelectorAll('.menu-group'));
  var toggle = document.querySelector('.nav-toggle');
  var all = toggle ? groups.concat([toggle]) : groups;

  function closeAll(except) {
    all.forEach(function (d) { if (d !== except) d.removeAttribute('open'); });
  }

  all.forEach(function (d) {
    d.addEventListener('toggle', function () { if (d.open) closeAll(d); });
  });

  document.addEventListener('click', function (e) {
    all.forEach(function (d) {
      if (d.open && !d.contains(e.target)) d.removeAttribute('open');
    });
    if (toggle && toggle.open && e.target.closest && e.target.closest('.nav-mobile a')) {
      toggle.removeAttribute('open');
    }
  });

  document.addEventListener('keydown', function (e) {
    if (e.key !== 'Escape') return;
    for (var i = 0; i < all.length; i++) {
      if (all[i].open) {
        all[i].removeAttribute('open');
        var s = all[i].querySelector('summary');
        if (s) s.focus();
        return;
      }
    }
  });

  if (window.matchMedia) {
    var mq = window.matchMedia('(min-width: 56rem)');
    var onChange = function () { closeAll(null); };
    if (mq.addEventListener) mq.addEventListener('change', onChange);
    else if (mq.addListener) mq.addListener(onChange);
  }

  var themeBtn = document.querySelector('.theme-toggle');
  if (themeBtn) {
    var KEY = 'radio2-theme';
    var root = document.documentElement;
    var dark = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;
    var system = function () { return dark && dark.matches ? 'dark' : 'light'; };
    var effective = function () {
      var t = root.dataset.theme;
      return t === 'light' || t === 'dark' ? t : system();
    };
    var label = function () {
      themeBtn.setAttribute('aria-label', 'Switch to ' + (effective() === 'dark' ? 'light' : 'dark') + ' theme');
    };
    themeBtn.addEventListener('click', function () {
      var next = effective() === 'dark' ? 'light' : 'dark';
      var follow = next === system();
      try {
        if (follow) localStorage.removeItem(KEY);
        else localStorage.setItem(KEY, next);
      } catch (e) {}
      if (follow) delete root.dataset.theme;
      else root.dataset.theme = next;
      label();
    });
    if (dark) {
      if (dark.addEventListener) dark.addEventListener('change', label);
      else if (dark.addListener) dark.addListener(label);
    }
    label();
    themeBtn.hidden = false;
  }
})();
