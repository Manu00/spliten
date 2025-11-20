/** @type {import('tailwindcss').Config} */
module.exports = {
  darkMode: 'media',
  content: [
    './src/**/*.{html,js,svelte,ts}',
    './src/*.{html,js,svelte,ts}'
  ],
  theme: {
    extend: {
      colors: {
        primary: 'rgb(var(--color-primary) / <alpha-value>)',
        'primary-dark': 'rgb(var(--color-primary-dark) / <alpha-value>)',
        accent: 'rgb(var(--color-accent) / <alpha-value>)'
      },
      backgroundColor: {
        page: 'var(--bg)',
        surface: 'var(--surface)'
      },
      textColor: {
        default: 'var(--text)',
        muted: 'var(--muted)'
      },
      boxShadow: {
        card: 'var(--card-shadow)'
      },
      borderRadius: {
        DEFAULT: 'var(--radius)'
      }
    }
  },
  plugins: [
    require('@tailwindcss/forms')
  ]
};