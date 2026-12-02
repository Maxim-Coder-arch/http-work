import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    proxy: {
      '/mini': {
        target: 'http://127.0.0.1:8000',
        changeOrigin: false,
        rewrite: (path) => path.replace(/^\/mini/, '') || '/',
      },
    },
  },
})
