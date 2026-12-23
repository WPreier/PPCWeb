(function () {
  var SUPPORTED = [
    'cs', 'da', 'de', 'en', 'es', 'et', 'fi', 'fr', 'ga', 'hr', 'hu',
    'it', 'lt', 'lv', 'mt', 'nl', 'pl', 'pt', 'ro', 'sk', 'sl', 'sv'
  ];
  var DEFAULT_LANG = 'de';

  var params = new URLSearchParams(window.location.search || '');
  if (params.get('choose') === '1') return;

  var script = document.currentScript;
  var targetPage = (script && script.getAttribute('data-target-page')) || '';

  var pickLang = function () {
    try {
      var saved = (localStorage.getItem('ppc_lang') || '').toLowerCase();
      if (SUPPORTED.indexOf(saved) !== -1) return saved;
    } catch (e) {}

    var candidates = [];
    if (Array.isArray(navigator.languages) && navigator.languages.length) {
      candidates = navigator.languages;
    } else if (navigator.language) {
      candidates = [navigator.language];
    }

    for (var i = 0; i < candidates.length; i++) {
      var raw = String(candidates[i] || '').toLowerCase();
      var base = raw.split('-')[0].split('_')[0];
      if (SUPPORTED.indexOf(base) !== -1) return base;
    }
    return DEFAULT_LANG;
  };

  var lang = pickLang();
  var hash = window.location.hash || '';
  var dest = lang + '/' + targetPage + hash;
  window.location.replace(dest);
})();
