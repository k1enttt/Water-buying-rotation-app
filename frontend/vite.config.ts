import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'
import { VitePWA } from 'vite-plugin-pwa'

export default defineConfig({
  plugins: [
    react(),
    VitePWA({
      // injectManifest chứ không phải generateSW: cần tự viết handler cho sự kiện
      // push, mà service worker do plugin sinh thì không chèn thêm được (§11.2).
      strategies: 'injectManifest',
      srcDir: 'src',
      filename: 'sw.ts',
      // 'prompt' chứ không phải 'autoUpdate': tự tải lại giữa chừng có thể nuốt
      // mất thao tác đang dở. Hỏi một câu rồi để người dùng chọn (§12.1).
      registerType: 'prompt',
      includeAssets: ['favicon.svg', 'icon.svg'],
      manifest: {
        name: 'Tới Lượt',
        short_name: 'Tới Lượt',
        description: 'Quản lý lượt mua nước cho nhóm ở chung',
        lang: 'vi',
        display: 'standalone',
        start_url: '/',
        theme_color: '#228be6',
        background_color: '#ffffff',
        icons: [
          { src: 'pwa-192.png', sizes: '192x192', type: 'image/png' },
          { src: 'pwa-512.png', sizes: '512x512', type: 'image/png' },
          // maskable để Android bo góc mà không cắt mất giọt nước
          {
            src: 'pwa-maskable-512.png',
            sizes: '512x512',
            type: 'image/png',
            purpose: 'maskable',
          },
        ],
      },
      injectManifest: {
        // CHỈ cache vỏ ứng dụng, không cache /api.
        //
        // Cache phản hồi API đã đăng nhập là chuốc lấy dữ liệu cũ và nguy cơ lộ
        // dữ liệu người này sang người kia trên máy dùng chung. Phần đọc offline
        // thuộc về TanStack Query persist (§12.2), một cơ chế khác hẳn.
        globPatterns: ['**/*.{js,css,html,svg,png}'],
      },
    }),
  ],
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
