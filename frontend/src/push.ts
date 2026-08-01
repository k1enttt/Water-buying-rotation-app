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
