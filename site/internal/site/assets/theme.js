(function () {
  try {
    var t = localStorage.getItem('radio2-theme');
    if (t === 'light' || t === 'dark') document.documentElement.dataset.theme = t;
  } catch (e) {}
})();
