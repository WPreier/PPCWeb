document.addEventListener('DOMContentLoaded', () => {
  const root = document.documentElement;

  /* Mobiles Menü */
  const toggle = document.querySelector('.menu-toggle');
  const nav = document.querySelector('.nav-links');
  const openLabel = (toggle && toggle.dataset.labelOpen) || 'Menü öffnen';
  const closeLabel = (toggle && toggle.dataset.labelClose) || 'Menü schließen';

  const closeMenu = () => {
    if (!nav || !toggle) return;
    nav.classList.remove('open');
    toggle.setAttribute('aria-expanded', 'false');
    toggle.setAttribute('aria-label', openLabel);
  };

  if (toggle && nav) {
    toggle.addEventListener('click', () => {
      const open = nav.classList.toggle('open');
      toggle.setAttribute('aria-expanded', open ? 'true' : 'false');
      toggle.setAttribute('aria-label', open ? closeLabel : openLabel);
    });

    nav.querySelectorAll('a').forEach((link) => link.addEventListener('click', closeMenu));

    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && nav.classList.contains('open')) {
        closeMenu();
        toggle.focus();
      }
    });
  }

  /* Sprachumschalter */
  const langSwitcher = document.querySelector('.lang-switcher');
  if (langSwitcher) {
    const langBtn = langSwitcher.querySelector('.lang-toggle');
    const langMenu = langSwitcher.querySelector('.lang-menu');
    const closeLang = () => {
      if (!langBtn || !langMenu) return;
      langSwitcher.classList.remove('open');
      langBtn.setAttribute('aria-expanded', 'false');
    };
    if (langBtn && langMenu) {
      langBtn.addEventListener('click', (e) => {
        e.stopPropagation();
        const open = langSwitcher.classList.toggle('open');
        langBtn.setAttribute('aria-expanded', open ? 'true' : 'false');
      });
      langMenu.querySelectorAll('a[data-lang]').forEach((a) => {
        a.addEventListener('click', () => {
          try {
            localStorage.setItem('ppc_lang', a.dataset.lang);
          } catch (e) {}
        });
      });
      document.addEventListener('click', (e) => {
        if (!langSwitcher.contains(e.target)) closeLang();
      });
      document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape' && langSwitcher.classList.contains('open')) {
          closeLang();
          langBtn.focus();
        }
      });
    }
  }

  document.querySelectorAll('a[data-lang-choice]').forEach((a) => {
    a.addEventListener('click', () => {
      try {
        localStorage.setItem('ppc_lang', a.dataset.langChoice);
      } catch (e) {}
    });
  });

  /* Hell / Dunkel */
  const themeBtn = document.getElementById('theme-toggle');
  const darkLabel = (themeBtn && themeBtn.dataset.labelDark) || 'Dunkelmodus aktivieren';
  const lightLabel = (themeBtn && themeBtn.dataset.labelLight) || 'Hellmodus aktivieren';

  const applyTheme = (theme) => {
    if (theme === 'dark') {
      root.setAttribute('data-theme', 'dark');
      if (themeBtn) themeBtn.setAttribute('aria-label', lightLabel);
    } else {
      root.removeAttribute('data-theme');
      if (themeBtn) themeBtn.setAttribute('aria-label', darkLabel);
    }
  };

  let saved = null;
  try { saved = localStorage.getItem('theme'); } catch (e) {}
  if (saved === 'dark' || saved === 'light') {
    applyTheme(saved);
  } else if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
    applyTheme('dark');
  } else {
    applyTheme('light');
  }

  if (themeBtn) {
    themeBtn.addEventListener('click', () => {
      const next = root.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
      try { localStorage.setItem('theme', next); } catch (e) {}
      applyTheme(next);
    });
  }
});
