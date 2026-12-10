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
          DEFAULT: '#000000',
          raised: '#171717',
          border: '#404040',
        },
        accent: {
          DEFAULT: '#ffffff',
          muted: '#d4d4d4',
        },
      },
    },
  },
  plugins: [],
}
