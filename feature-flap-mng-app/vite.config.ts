import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    react({
      babel: {
        plugins: [['babel-plugin-react-compiler']],
      },
    }),
  ],
  server: {
    proxy: {
      '/apps': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/environments': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/flags': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
