/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        primary: {
          DEFAULT: '#FF7FAC',
          50: '#FFF0F5',
          100: '#FFE4E9',
          200: '#FFCDD9',
          300: '#FF9EB5',
          400: '#FF7FAC',
          500: '#F33B7C',
          600: '#C92462',
          700: '#991B4B',
          800: '#691233',
          900: '#380A1B',
        },
      },
    },
  },
  plugins: [],
}
