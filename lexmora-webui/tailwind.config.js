/** @type {import('tailwindcss').Config} */
// Helix theme tokens (helix-webui/src/index.css) ported to Tailwind v3:
// colors resolve from CSS vars defined per [data-theme] in src/style.css,
// so light/dark/system switching needs no class rewrites.
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  // theme.ts toggles the `dark` class alongside data-theme for any dark: utilities.
  darkMode: 'class',
  theme: {
    extend: {
      fontFamily: {
        sans: ['Vazirmatn', 'system-ui', 'sans-serif'],
        geek: ['"Share Tech Mono"', 'ui-monospace', 'monospace'],
      },
      colors: {
        surface: {
          DEFAULT: 'rgb(var(--color-paper) / <alpha-value>)',
          raised: 'rgb(var(--color-fog) / <alpha-value>)',
          border: 'rgb(var(--color-line) / <alpha-value>)',
        },
        accent: {
          DEFAULT: 'rgb(var(--color-moss) / <alpha-value>)',
          muted: 'rgb(var(--color-moss-deep) / <alpha-value>)',
        },
        ink: 'rgb(var(--color-ink) / <alpha-value>)',
        muted: 'rgb(var(--color-muted) / <alpha-value>)',
        danger: 'rgb(var(--color-danger) / <alpha-value>)',
      },
    },
  },
  plugins: [],
}
