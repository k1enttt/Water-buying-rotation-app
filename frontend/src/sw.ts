/// <reference lib="webworker" />
import { createHandlerBoundToURL, precacheAndRoute } from 'workbox-precaching'
import { NavigationRoute, registerRoute } from 'workbox-routing'

declare const self: ServiceWorkerGlobalScope

// Service worker tự viết thay vì để plugin sinh, vì cần bắt sự kiện push —
// generateSW không cho chèn handler riêng.

precacheAndRoute(self.__WB_MANIFEST)

// Offline vẫn mở được app: mọi điều hướng rơi về index.html đã cache, trừ API và
// trang quản trị của PocketBase.
registerRoute(
  new NavigationRoute(createHandlerBoundToURL('index.html'), {
    denylist: [/^\/api/, /^\/_/],
  }),
)

// Bấm "Tải lại" ở thông báo có bản mới sẽ gửi tin này xuống.
self.addEventListener('message', (event) => {
  if (event.data?.type === 'SKIP_WAITING') void self.skipWaiting()
})

self.addEventListener('push', (event) => {
  // Không tin tuyệt đối vào payload: push hỏng định dạng cũng không được làm
  // service worker văng, vì nó còn phục vụ cả việc mở app offline.
  let data: { title?: string; body?: string; room?: string } = {}
  try {
    data = event.data?.json() ?? {}
  } catch {
    data = {}
  }

  event.waitUntil(
    self.registration.showNotification(data.title || 'Tới Lượt', {
      body: data.body,
      icon: '/pwa-192.png',
      badge: '/pwa-192.png',
      lang: 'vi',
      data: { room: data.room },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const room = event.notification.data?.room
  const target = room ? `/r/${room}` : '/'

  // Ưu tiên nhảy vào cửa sổ đang mở thay vì mở thêm tab mới — người dùng bấm
  // thông báo là muốn xem ngay, không muốn app mở hai bản.
  event.waitUntil(
    (async () => {
      const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
      for (const client of windows) {
        await client.navigate(target)
        return client.focus()
      }
      return self.clients.openWindow(target)
    })(),
  )
})
