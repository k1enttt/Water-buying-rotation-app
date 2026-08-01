// Vài hàm định dạng dùng chung giữa trang chủ và lịch sử.

function parse(iso: string): Date {
  // PocketBase trả "2026-07-01 08:00:00.000Z", Safari không đọc được dấu cách.
  return new Date(iso.replace(' ', 'T'))
}

function startOfDay(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
}

/** formatWhen đổi mốc thời gian sang cách nói của người Việt trong mockup. */
export function formatWhen(iso: string): string {
  const at = parse(iso)
  const clock = at.toLocaleTimeString('vi-VN', { hour: '2-digit', minute: '2-digit' })
  const days = Math.floor((startOfDay(new Date()) - startOfDay(at)) / 86_400_000)
  if (days === 0) return `hôm nay ${clock}`
  if (days === 1) return `hôm qua ${clock}`
  return at.toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit' })
}

/** monthKey dùng để gom nhóm, monthLabel để hiển thị tiêu đề nhóm. */
export function monthKey(iso: string): string {
  const at = parse(iso)
  return `${at.getFullYear()}-${at.getMonth()}`
}

export function monthLabel(iso: string): string {
  const at = parse(iso)
  return `Tháng ${at.getMonth() + 1} · ${at.getFullYear()}`
}
