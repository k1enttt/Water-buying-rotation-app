import { pb } from './pocketbase'

// Đăng ký nhận thông báo đẩy. Toàn bộ phần này là tùy chọn — từ chối quyền thì
// hộp thư trong app vẫn đủ, không mất thông tin nào (§11.2).

const ASKED_KEY = 'toiluot:push-asked'

/** alreadyAsked cho biết đã hỏi xin quyền lần nào chưa, để không hỏi lại mãi. */
export function alreadyAsked(): boolean {
  return localStorage.getItem(ASKED_KEY) === '1'
}

export function markAsked() {
  localStorage.setItem(ASKED_KEY, '1')
}

export function pushSupported(): boolean {
  return 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window
}

/**
 * canAskForPush đúng khi còn cửa để hỏi: trình duyệt hỗ trợ, chưa hỏi lần nào,
 * và người dùng chưa cấp cũng chưa từ chối.
 *
 * Trên iPhone, PushManager chỉ tồn tại khi app đã được thêm vào Màn hình chính
 * (Safari 16.4+), nên hàm này tự trả false ở tab Safari thường — đúng ý muốn,
 * hỏi ở đó cũng không xin được gì.
 */
export function canAskForPush(): boolean {
  return pushSupported() && !alreadyAsked() && Notification.permission === 'default'
}

/**
 * disablePush gỡ máy này khỏi tài khoản đang đăng nhập.
 *
 * Dùng getRegistration() chứ không phải `ready`: `ready` không bao giờ resolve
 * khi chưa có service worker nào, và treo ở đây là treo luôn nút Đăng xuất.
 *
 * KHÔNG gọi subscription.unsubscribe(): giữ lại đăng ký phía trình duyệt thì
 * lần đăng nhập sau syncPush() gắn ngay endpoint đó vào tài khoản mới, khỏi
 * phải xin quyền lại.
 */
export async function disablePush() {
  if (!pushSupported()) return
  const registration = await navigator.serviceWorker.getRegistration()
  const subscription = await registration?.pushManager.getSubscription()
  if (subscription) {
    await pb.send('/api/push/unsubscribe', { method: 'POST', body: subscription.toJSON() })
  }
}

/**
 * syncPush đăng ký lại khi quyền đã có mà server chưa chắc biết máy này.
 *
 * Quyền và đăng ký là hai thứ khác nhau, và chỉ có nút bấm trong app mới tạo ra
 * đăng ký. Cấp quyền từ Cài đặt điện thoại, hoặc để trình duyệt xoay vòng
 * subscription, hoặc bị server dọn vì endpoint trả 410 — cả ba đều để lại máy ở
 * trạng thái `granted` mà server rỗng, và không còn nút nào để bấm vì màn Cài
 * đặt thấy `granted` là ẩn nút đi.
 *
 * Gọi mỗi lần mở app cho gọn: đã cấp quyền thì requestPermission() trả về ngay
 * không hiện hộp thoại, getSubscription() trả lại cái sẵn có, và server dedupe
 * theo endpoint. Chạy thừa không hại gì.
 */
export async function syncPush() {
  if (pushSupported() && Notification.permission === 'granted') await enablePush()
}

/** enablePush xin quyền rồi đăng ký thiết bị này với server. */
export async function enablePush(): Promise<boolean> {
  markAsked()
  if (!pushSupported()) return false

  if ((await Notification.requestPermission()) !== 'granted') return false

  const { enabled, publicKey } = await pb.send<{ enabled: boolean; publicKey?: string }>(
    '/api/push/key',
    {},
  )
  if (!enabled || !publicKey) return false

  const registration = await navigator.serviceWorker.ready
  const subscription =
    (await registration.pushManager.getSubscription()) ??
    // applicationServerKey nhận thẳng chuỗi base64url theo Push API, khỏi phải
    // tự chuyển sang Uint8Array.
    (await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: publicKey,
    }))

  await pb.send('/api/push/subscribe', { method: 'POST', body: subscription.toJSON() })
  return true
}
