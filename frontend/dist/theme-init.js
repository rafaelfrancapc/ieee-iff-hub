(function () {
  var key = 'hub-theme';
  var stored = 'system';
  try {
    stored = localStorage.getItem(key) || 'system';
  } catch (e) {
    stored = 'system';
  }
  var prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
  var resolved = stored === 'dark' || (stored === 'system' && prefersDark) ? 'dark' : 'light';
  var root = document.documentElement;
  root.setAttribute('data-mode', stored);
  if (resolved === 'dark') {
    root.classList.add('dark');
  } else {
    root.classList.remove('dark');
  }
})();
