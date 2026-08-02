import { Alert, Anchor, Collapse, Text } from '@mantine/core'
import { IconAlertTriangle } from '@tabler/icons-react'
import { useRef } from 'react'
import { Link } from 'react-router'

import { formatWhen } from './format'
import type { Purchase } from './pocketbase'

/**
 * Nhắc admin còn bản ghi đang treo (§7.4).
 *
 * Đặt ở Trang chủ chứ không phải hộp thư: admin nhận đúng một thông báo lúc bản
 * ghi bị phản đối, đọc xong là hết — mà treo thì kéo dài tới khi có người quyết.
 * Trang chủ là chỗ admin đằng nào cũng mở, chuông thì có thể không.
 *
 * Nói rõ hậu quả chứ không chỉ "có việc cần bạn": bản ghi treo không được tính
 * vào điểm cân bằng, nên để lâu là cả phòng xếp lượt trên một bảng số thiếu.
 */
export function DisputedBanner({
  roomId,
  purchases,
  bottleLabel,
}: {
  roomId: string
  purchases: Purchase[]
  bottleLabel: string
}) {
  // Giữ nội dung cũ để còn thứ mà vẽ trong lúc dải đang thu lại — xem ConfirmCard.
  const lastRef = useRef<Purchase[]>([])
  if (purchases.length) lastRef.current = purchases
  const items = purchases.length ? purchases : lastRef.current

  if (!items.length) return null

  const one = items.length === 1 ? items[0] : null

  return (
    <Collapse expanded={purchases.length > 0} transitionDuration={240}>
      <Alert color="red" variant="light" icon={<IconAlertTriangle size={18} />}>
        <Text size="sm" fw={600}>
          {one
            ? `Bản ghi của ${one.expand?.credited_to?.[0]?.display_name ?? 'ai đó'} đang bị treo`
            : `${items.length} bản ghi đang bị treo`}
        </Text>
        <Text size="xs" mt={4}>
          {one && `${one.quantity} ${bottleLabel} · ${formatWhen(one.occurred_at)}. `}
          Chưa được tính vào điểm cân bằng của ai, nên thứ tự lượt hiện đang thiếu phần này. Bạn xem
          rồi chọn giữ nguyên hay hủy giúp nhé.
        </Text>
        {/* Trỏ thẳng vào bộ lọc chứ không phải cả trang Lịch sử: admin mở ra là
            thấy đúng những bản đang treo, khỏi phải tự tìm trong danh sách dài. */}
        <Anchor
          component={Link}
          to={`/r/${roomId}/history?state=disputed`}
          size="xs"
          fw={600}
          mt={6}
          display="block"
        >
          Mở Lịch sử để xử lý
        </Anchor>
      </Alert>
    </Collapse>
  )
}
