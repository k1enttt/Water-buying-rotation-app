import PocketBase from 'pocketbase'

// Cùng origin: khi chạy thật, một binary PocketBase phục vụ cả API lẫn web app.
// Lúc dev, vite proxy /api sang cổng 8090 (xem vite.config.ts).
export const pb = new PocketBase(window.location.origin)

// SDK mặc định hủy request cũ khi có request trùng key. Với TanStack Query chạy
// nhiều truy vấn song song, cơ chế đó hủy nhầm request đang cần.
pb.autoCancellation(false)
