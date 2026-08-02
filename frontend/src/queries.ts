import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  pb,
  type AppNotification,
  type InvitePreview,
  type Membership,
  type NextResponse,
  type NotificationPrefs,
  type Purchase,
  type QuietHours,
  type Room,
  type User,
} from './pocketbase'

// File duy nhất chạm vào pb.collection. Giữ mọi truy vấn ở một chỗ để kiểu bản
// ghi không rò ra khắp các màn.

// roomId nằm ở vị trí thứ hai để một lần invalidate ['room', id] quét sạch cả
// next, memberships lẫn purchases — đúng những thứ mà một lần mua làm đổi.
export const keys = {
  rooms: ['rooms'] as const,
  room: (id: string) => ['room', id] as const,
  memberships: (id: string) => ['room', id, 'memberships'] as const,
  next: (id: string) => ['room', id, 'next'] as const,
  purchases: (id: string) => ['room', id, 'purchases'] as const,
  history: (id: string, withVoided: boolean) => ['room', id, 'history', withVoided] as const,
  awaiting: (id: string, me: string) => ['room', id, 'awaiting', me] as const,
  disputed: (id: string) => ['room', id, 'disputed'] as const,
  invite: (code: string) => ['invite', code] as const,
  notifications: ['notifications'] as const,
}

export function useRooms() {
  return useQuery({
    queryKey: keys.rooms,
    queryFn: () => pb.collection('rooms').getFullList<Room>({ sort: '-updated' }),
  })
}

export function useRoom(roomId: string) {
  return useQuery({
    queryKey: keys.room(roomId),
    queryFn: () => pb.collection('rooms').getOne<Room>(roomId),
  })
}

export function useMemberships(roomId: string) {
  return useQuery({
    queryKey: keys.memberships(roomId),
    queryFn: () =>
      pb.collection('memberships').getFullList<Membership>({
        filter: pb.filter('room = {:room} && status != "left"', { room: roomId }),
        sort: 'rotation_order',
      }),
  })
}

export function useNextBuyer(roomId: string) {
  return useQuery({
    queryKey: keys.next(roomId),
    queryFn: () => pb.send<NextResponse>(`/api/rooms/${roomId}/next`, {}),
  })
}

export function useRecentPurchases(roomId: string) {
  return useQuery({
    queryKey: keys.purchases(roomId),
    queryFn: () =>
      pb.collection('purchases').getList<Purchase>(1, 20, {
        filter: pb.filter('room = {:room} && status != "void"', { room: roomId }),
        sort: '-occurred_at',
        expand: 'credited_to,created_by',
      }),
  })
}

export function useHistory(roomId: string, withVoided: boolean) {
  return useQuery({
    queryKey: keys.history(roomId, withVoided),
    queryFn: () =>
      pb.collection('purchases').getFullList<Purchase>({
        filter: withVoided
          ? pb.filter('room = {:room}', { room: roomId })
          : pb.filter('room = {:room} && status != "void"', { room: roomId }),
        sort: '-occurred_at',
        expand: 'credited_to,created_by',
      }),
  })
}

export function useInvite(code: string) {
  return useQuery({
    queryKey: keys.invite(code),
    queryFn: () => pb.send<InvitePreview>(`/api/invites/${code}`, {}),
    retry: false, // mã sai là 404, thử lại chẳng ích gì
  })
}

// --- mutation ---------------------------------------------------------------

export function useCreateRoom() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { name: string; unitLabel: string; memberNames: string[] }) =>
      pb.send<{ id: string; name: string; code: string }>('/api/rooms', {
        method: 'POST',
        body,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.rooms }),
  })
}

export function useClaimMembership(code: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: {
      membershipId?: string
      displayName?: string
      // Xác nhận đã hiểu là vào phòng này thì rời phòng đang ở. Server làm cả
      // hai trong một transaction, client không tự gọi /leave rồi mới claim.
      leaveCurrent?: boolean
    }) =>
      pb.send<{ roomId: string; membershipId: string }>(`/api/invites/${code}/claim`, {
        method: 'POST',
        body,
      }),
    // Đổi phòng đụng vào cả phòng cũ lẫn phòng mới nên quét sạch cache.
    onSuccess: () => qc.invalidateQueries(),
  })
}

export function useVoidPurchase(roomId: string) {
  const qc = useQueryClient()
  return useMutation({
    // Không xoá bản ghi: đổi trạng thái, hook backend lo phần bút toán nghịch đảo.
    // Quyền hủy do server quyết (người tạo trong cửa sổ sửa, hoặc admin) — không
    // chép lại luật đó sang đây, cứ để server từ chối rồi hiện lỗi.
    // Xin expand ngay trong lời gọi: bản ghi trả về được hiển thị lại một nhịp
    // với dấu gạch ngang, không có expand thì mất tên người mua thành "Ai đó".
    mutationFn: ({ id, reason }: { id: string; reason: string }) =>
      pb
        .collection('purchases')
        .update<Purchase>(
          id,
          { status: 'void', void_reason: reason },
          { expand: 'credited_to,created_by' },
        ),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.room(roomId) }),
  })
}

/**
 * useConfirmPurchase và useDisputePurchase đổi trạng thái một lần mua (§5.3 E22).
 *
 * Không chép luật phân quyền sang đây — ai được xác nhận, ai được gỡ phản đối là
 * do hook backend quyết. Client cứ gửi, server từ chối thì hiện lỗi của server.
 * Hai bản sao của cùng một luật là hai bản sao sẽ lệch nhau.
 */
export function useConfirmPurchase(roomId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) =>
      pb
        .collection('purchases')
        .update<Purchase>(id, { status: 'confirmed' }, { expand: 'credited_to,created_by' }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.room(roomId) })
      qc.invalidateQueries({ queryKey: keys.notifications })
    },
  })
}

export function useDisputePurchase(roomId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) =>
      pb
        .collection('purchases')
        .update<Purchase>(id, { status: 'disputed' }, { expand: 'credited_to,created_by' }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.room(roomId) })
      qc.invalidateQueries({ queryKey: keys.notifications })
    },
  })
}

/**
 * useDisputed lấy những bản ghi đang bị treo chờ admin phân xử.
 *
 * Cron tự xác nhận chỉ đụng `pending`, không đụng `disputed` — tranh chấp cần
 * người quyết chứ không nên có bộ đếm giờ tự xử. Nhưng vì vậy một bản ghi bị
 * treo sẽ nằm đó mãi nếu không ai nhắc, và trong lúc đó thứ tự lượt của cả
 * phòng chạy trên bảng số thiếu một lần mua.
 */
export function useDisputed(roomId: string, enabled: boolean) {
  return useQuery({
    queryKey: keys.disputed(roomId),
    enabled,
    queryFn: () =>
      pb.collection('purchases').getFullList<Purchase>({
        filter: pb.filter('room = {:room} && status = "disputed"', { room: roomId }),
        sort: '-occurred_at',
        expand: 'credited_to,created_by',
      }),
  })
}

/** useAwaitingMe lấy những lần mua người khác ghi hộ mà đang chờ chính bạn trả lời. */
export function useAwaitingMe(roomId: string, myMembershipId: string) {
  return useQuery({
    queryKey: keys.awaiting(roomId, myMembershipId),
    enabled: !!myMembershipId,
    queryFn: () =>
      pb.collection('purchases').getFullList<Purchase>({
        filter: pb.filter('room = {:room} && status = "pending" && credited_to ~ {:me}', {
          room: roomId,
          me: myMembershipId,
        }),
        sort: '-occurred_at',
        expand: 'credited_to,created_by',
      }),
  })
}

export function useNotifications() {
  return useQuery({
    queryKey: keys.notifications,
    queryFn: () =>
      pb.collection('notifications').getFullList<AppNotification>({
        sort: '-created',
        expand: 'actor',
      }),
    // Hộp thư là thứ người dùng liếc để biết có gì mới, nên làm mới thường hơn.
    refetchInterval: 60_000,
  })
}

export function useMarkNotificationRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) =>
      pb.collection('notifications').update(id, { read_at: new Date().toISOString() }),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.notifications }),
  })
}

export function useNudge(roomId: string) {
  return useMutation({
    mutationFn: (body: { membershipId?: string; note?: string }) =>
      pb.send<{ delivered: boolean; recipient: string }>(`/api/rooms/${roomId}/nudge`, {
        method: 'POST',
        body,
      }),
  })
}

export function useLeaveRoom(roomId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () =>
      pb.send<{ ok: boolean; archived: boolean }>(`/api/rooms/${roomId}/leave`, { method: 'POST' }),
    onSuccess: () => qc.invalidateQueries(),
  })
}

export function useSwapRotation(roomId: string) {
  const qc = useQueryClient()
  return useMutation({
    // Đổi chỗ hai người trong vòng = đổi rotation_order của đúng hai bản ghi.
    // updateRule của memberships đã cho thành viên phòng sửa, khỏi cần route riêng.
    mutationFn: async (pair: [{ id: string; order: number }, { id: string; order: number }]) => {
      const [a, b] = pair
      await pb.collection('memberships').update(a.id, { rotation_order: b.order })
      await pb.collection('memberships').update(b.id, { rotation_order: a.order })
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.room(roomId) }),
  })
}

/**
 * useTransferAdmin trao quyền trưởng phòng cho người khác.
 *
 * Phải đi qua route riêng chứ không PATCH thẳng `memberships.role`: vai trưởng
 * phòng nằm ở ba chỗ (`memberships.role`, `rooms.admin_users`, `rooms.owner`) và
 * cả ba phải đổi cùng lúc. Từ migration 1785672000, client cũng không còn ghi
 * được vào memberships của người khác nữa.
 */
export function useTransferAdmin(roomId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (membershipId: string) =>
      pb.send(`/api/rooms/${roomId}/transfer`, {
        method: 'POST',
        body: { membershipId },
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.room(roomId) })
      qc.invalidateQueries({ queryKey: keys.rooms })
    },
  })
}

export function useUpdateRoom(roomId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (patch: { name?: string; settings?: Room['settings'] }) =>
      pb.collection('rooms').update<Room>(roomId, patch),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.room(roomId) })
      qc.invalidateQueries({ queryKey: keys.rooms })
    },
  })
}

/**
 * useUpdateMe ghi cài đặt cá nhân lên chính tài khoản đang đăng nhập.
 *
 * SDK tự đồng bộ lại pb.authStore sau khi update trúng bản ghi đang đăng nhập,
 * nên không cần invalidate gì. Nhưng cũng đừng trông vào đó để vẽ lại màn hình:
 * useAuthUser lấy snapshot là `token`, mà token không đổi khi chỉ đổi record —
 * useSyncExternalStore sẽ bỏ qua. Component gọi hàm này phải tự giữ state.
 */
export function useUpdateMe() {
  return useMutation({
    mutationFn: (patch: { quiet_hours?: QuietHours; notification_prefs?: NotificationPrefs }) =>
      pb.collection('users').update<User>(pb.authStore.record?.id ?? '', patch),
  })
}

export function useRecordPurchase(roomId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: {
      credited_to: string[]
      quantity: number
      occurred_at: string
      note?: string
    }) => pb.collection('purchases').create<Purchase>({ room: roomId, ...body }),
    // Một lần mua đổi cả điểm cân bằng, người tới lượt lẫn dòng thời gian, nên
    // quét cả nhánh ['room', id] thay vì liệt kê từng khóa.
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.room(roomId) }),
  })
}
