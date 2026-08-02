import PocketBase, { type ClientResponseError, type RecordModel } from 'pocketbase'
import { useSyncExternalStore } from 'react'

// Cùng origin: khi chạy thật, một binary PocketBase phục vụ cả API lẫn web app.
// Lúc dev, vite proxy /api sang cổng 8090 (xem vite.config.ts).
export const pb = new PocketBase(window.location.origin)

// SDK mặc định hủy request cũ khi có request trùng key. Với TanStack Query chạy
// nhiều truy vấn song song, cơ chế đó hủy nhầm request đang cần.
pb.autoCancellation(false)

// Token sống 5 ngày và có cờ gia hạn được, nhưng SDK không tự gia hạn. Không gọi
// thì người dùng mở app mỗi ngày vẫn bị đá ra đăng nhập lại đúng ngày thứ sáu.
//
// Gọi luôn lúc nạp trang, không chờ: nếu server từ chối (tài khoản bị xóa, token
// bị thu hồi) thì phiên bị dọn và RequireAuth đưa về màn đăng nhập. Đây cũng là
// chỗ duy nhất hỏi server xem phiên còn giá trị thật không — isValid chỉ xem hạn
// ghi trong token chứ không hỏi ai.
if (pb.authStore.isValid) {
  pb.collection('users')
    .authRefresh()
    .catch((err: ClientResponseError) => {
      // CHỈ dọn khi server thật sự từ chối. Mất mạng cũng ném lỗi ở đây, mà đá
      // người dùng ra vì wifi chập chờn thì tệ hơn nhiều so với việc giữ phiên
      // và để họ dùng tiếp bằng dữ liệu đã cache.
      if (err?.status === 401 || err?.status === 403) {
        pb.authStore.clear()
      }
    })
}

/**
 * useAuthUser đọc trạng thái đăng nhập từ pb.authStore.
 *
 * authStore đã tự lưu vào localStorage và tự đồng bộ giữa các tab, nên không
 * nhân bản nó sang state hay context — chỉ cần đăng ký nghe thay đổi.
 *
 * Snapshot phải là `token` (một chuỗi). KHÔNG dùng `record`: nó là getter
 * JSON.parse lại localStorage mỗi lần gọi nên trả về object mới mỗi lần,
 * useSyncExternalStore coi đó là thay đổi và render lại vô hạn.
 */
export function useAuthUser(): User | null {
  useSyncExternalStore(
    (onChange) => pb.authStore.onChange(onChange),
    () => pb.authStore.token,
  )
  return pb.authStore.isValid ? (pb.authStore.record as User | null) : null
}

// Chỉ khai báo những trường lát này thực sự đọc. Tên trường lấy từ migration.

/** Giờ yên lặng theo tài khoản, không theo phòng — xem §11.3 và E27. */
export interface QuietHours {
  from: string
  to: string
  enabled: boolean
}

export interface NotificationPrefs {
  purchaseRecorded?: boolean
}

export interface User extends RecordModel {
  name: string
  avatar: string
  // Trường JSON chưa ai đặt thì PocketBase trả về null, không phải object rỗng.
  quiet_hours: QuietHours | null
  notification_prefs: NotificationPrefs | null
}

export interface Room extends RecordModel {
  name: string
  code: string
  owner: string
  // Chỉ khai báo những khóa backend thật sự đọc. §8.3 của đặc tả liệt kê nhiều
  // hơn, nhưng phần còn lại chưa có gì phía sau.
  settings: { bottleLabel?: string; editWindowMinutes?: number; autoConfirmHours?: number }
}

export type MembershipStatus = 'active' | 'unavailable' | 'left'

export interface Membership extends RecordModel {
  room: string
  user: string
  display_name: string
  role: 'admin' | 'member'
  status: MembershipStatus
  rotation_order: number
  purchase_count: number
  last_purchased_at: string
}

export interface Purchase extends RecordModel {
  room: string
  credited_to: string[]
  quantity: number
  occurred_at: string
  note: string
  status: 'pending' | 'confirmed' | 'disputed' | 'void'
  void_reason: string
  created_by: string
  expand?: { credited_to?: Membership[]; created_by?: Membership }
}

// Kiểu trả về của các route tự viết.

export interface QueueEntry {
  membershipId: string
  displayName: string
  isYou: boolean
}

export interface Standing extends QueueEntry {
  purchaseCount: number
  lastPurchasedAt: string
  eligible: boolean
  // Đã quy đổi sẵn ra số bình. Dương = thiếu, 0 = đúng phần, âm = mua dư.
  // Điểm cân bằng dạng phân số không bao giờ ra tới đây (§4.6).
  shortfallBottles: number
}

/** Tiêu chí đã chọn ra người tới lượt — do backend quyết, xem §4.2. */
export type Criterion = 'balance' | 'last_purchased' | 'rotation' | 'only_candidate' | ''

export interface NextResponse {
  // null khi không ai đủ điều kiện mua (§5.4 E28).
  next: Standing | null
  queue: QueueEntry[]
  criterion: Criterion
  standings: Standing[]
}

export type NotificationType =
  | 'nudge'
  | 'turn_assigned'
  | 'purchase_recorded'
  | 'needs_confirm'
  | 'overdue'
  | 'dispute'

export interface AppNotification extends RecordModel {
  room: string
  recipient: string
  actor: string
  type: NotificationType
  title: string
  body: string
  // Rỗng = chưa đọc.
  read_at: string
  expand?: { actor?: Membership }
}

export interface InvitePreview {
  roomId: string
  roomName: string
  invitedBy: string
  alreadyIn: boolean
  // Phòng người xem đang ở, nếu khác phòng của lời mời. Mỗi người chỉ giữ một
  // phòng nên vào phòng này nghĩa là rời phòng kia.
  currentRoom: { id: string; name: string } | null
  members: {
    membershipId: string
    displayName: string
    purchaseCount: number
    claimed: boolean
    isYou: boolean
  }[]
}
