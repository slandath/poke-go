
/* Initialize Bootstrap tooltips on icon-only controls and anything marked for a tooltip. */
const initTooltips = () => {
    document.querySelectorAll('[data-bs-toggle="tooltip"], [data-bs-title]').forEach((element) => {
        bootstrap.Tooltip.getOrCreateInstance(element);
    });
};

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initTooltips);
} else {
    initTooltips();
}

/*
 * Bootstrap allows one component instance per element, so the theme tooltip sits
 * on the dropdown's wrapper. Keep it out of the way while the menu is open.
 */
document.addEventListener('show.bs.dropdown', (event) => {
    const tooltip = bootstrap.Tooltip.getInstance(event.target.closest('.theme-toggle'));
    tooltip?.hide();
    tooltip?.disable();
});
document.addEventListener('hidden.bs.dropdown', (event) => {
    bootstrap.Tooltip.getInstance(event.target.closest('.theme-toggle'))?.enable();
});

/*
 * Color mode toggler from Bootstrap's docs (https://getbootstrap.com/docs/5.3/customize/color-modes/),
 * adapted to swap Bootstrap Icons font classes instead of SVG sprite references.
 *
 * Copyright 2011-2026 The Bootstrap Authors
 * Licensed under the Creative Commons Attribution 3.0 Unported License.
 */
(() => {
    'use strict';

    const getStoredTheme = () => localStorage.getItem('theme');
    const setStoredTheme = (theme) => localStorage.setItem('theme', theme);

    const getPreferredTheme = () => {
        const storedTheme = getStoredTheme();
        if (storedTheme) {
            return storedTheme;
        }

        return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    };

    const setTheme = (theme) => {
        if (theme === 'auto') {
            document.documentElement.setAttribute(
                'data-bs-theme',
                window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light',
            );
        } else {
            document.documentElement.setAttribute('data-bs-theme', theme);
        }
    };

    setTheme(getPreferredTheme());

    const showActiveTheme = (theme, focus = false) => {
        const themeSwitcher = document.querySelector('#bd-theme');

        if (!themeSwitcher) {
            return;
        }

        const themeSwitcherText = document.querySelector('#bd-theme-text');
        const activeThemeIcon = document.querySelector('.theme-icon-active');
        const btnToActive = document.querySelector(`[data-bs-theme-value="${theme}"]`);
        const iconOfActiveBtn = btnToActive.querySelector('i.bi').dataset.icon;

        document.querySelectorAll('[data-bs-theme-value]').forEach((element) => {
            element.classList.remove('active');
            element.setAttribute('aria-pressed', 'false');
        });

        btnToActive.classList.add('active');
        btnToActive.setAttribute('aria-pressed', 'true');
        activeThemeIcon.classList.remove('bi-circle-half', 'bi-sun-fill', 'bi-moon-stars-fill');
        activeThemeIcon.classList.add(iconOfActiveBtn);
        const themeSwitcherLabel = `${themeSwitcherText.textContent} (${btnToActive.dataset.bsThemeValue})`;
        themeSwitcher.setAttribute('aria-label', themeSwitcherLabel);

        if (focus) {
            themeSwitcher.focus();
        }
    };

    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        const storedTheme = getStoredTheme();
        if (storedTheme !== 'light' && storedTheme !== 'dark') {
            setTheme(getPreferredTheme());
        }
    });

    window.addEventListener('DOMContentLoaded', () => {
        showActiveTheme(getStoredTheme() || 'auto');

        document.querySelectorAll('[data-bs-theme-value]').forEach((toggle) => {
            toggle.addEventListener('click', () => {
                const theme = toggle.getAttribute('data-bs-theme-value');
                setStoredTheme(theme);
                setTheme(theme);
                showActiveTheme(theme, true);
            });
        });
    });
})();
