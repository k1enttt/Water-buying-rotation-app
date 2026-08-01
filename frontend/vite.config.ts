import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  build: {
    // Binary PocketBase phục vụ thư mục này, nên bản build đổ thẳng vào đó.
    outDir: '../backend/pb_public',
    emptyOutDir: true,
  },
  server: {
    // Lúc dev, frontend chạy ở cổng riêng nên cần chuyển tiếp sang PocketBase.
    proxy: {
      '/api': 'http://127.0.0.1:8090',
      '/_': 'http://127.0.0.1:8090',
    },
  },
})
