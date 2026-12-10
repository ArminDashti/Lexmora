/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      fontFamily: {
        sans: ['Vazirmatn', 'system-ui', 'sans-serif'],
      },
      colors: {
        surface: {
          DEFAULT: '#1c1917',
          raised: '#292524',
          border: '#44403c',
        },
        accent: {
          DEFAULT: '#f59e0b',
          muted: '#d97706',
        },
      },
    },
  },
  plugins: [],
}
