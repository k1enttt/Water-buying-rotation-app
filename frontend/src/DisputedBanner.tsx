import { Alert, Anchor, Button, Collapse, Group, Stack, Text } from '@mantine/core'
import { IconAlertTriangle } from '@tabler/icons-react'
import { useRef } from 'react'
import { Link } from 'react-router'

import { formatWhen } from './format'
import type { Purchase } from './pocketbase'
import { useConfirmPurchase } from './queries'

/**
 * Nhắc admin còn bản ghi đang treo (§7.4).
 *
 * Đặt ở Trang chủ chứ không phải hộp thư: admin nhận đúng một thông báo lúc bản
 * ghi bị phản đối, đọc xong là hết — mà treo thì kéo dài tới khi có người quyết.
 * Trang chủ là chỗ admin đằng nào cũng mở, chuông thì có thể không.
 *
 * Cùng lối với thẻ "Bạn có mua …?": nói thẳng một bản ghi, quyết được ngay tại
 * chỗ, dư mới dẫn sang Lịch sử. Trước đây dải này chỉ kể lể rồi đẩy admin đi nơi
 * khác mới làm được việc.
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
  const confirm = useConfirmPurchase(roomId)

  // Bản cũ nhất trước: nó treo lâu nhất nên làm lệch thứ tự lượt lâu nhất.
  const current = purchases[purchases.length - 1] ?? null

  // Giữ lại để còn thứ mà vẽ trong lúc dải đang thu — xem ConfirmCard.
  const lastRef = useRef<Purchase | null>(null)
  if (current) lastRef.current = current
  const p = current ?? lastRef.current

  if (!p) return null

  const rest = Math.max(purchases.length - 1, 0)
  const who = p.expand?.credited_to?.[0]?.display_name ?? 'Ai đó'

  return (
    <Collapse expanded={purchases.length > 0} transitionDuration={240}>
      <Alert color="red" variant="light" icon={<IconAlertTriangle size={18} />} p="md">
        <Stack gap="xs" key={p.id} className="app-fade-in">
          <div>
            <Text size="sm" fw={700}>
              Bản ghi {p.quantity} {bottleLabel} của {who} bị phản đối
            </Text>
            {/* Giữ đúng mệnh đề đáng giá: treo thì cả phòng xếp lượt trên một
                bảng số thiếu. Bỏ câu "bạn xem rồi chọn giữ nguyên hay hủy" —
                hai cái nút bên dưới đã nói điều đó rồi. */}
            <Text size="xs" c="dimmed">
              {formatWhen(p.occurred_at)} · chưa tính vào lượt của ai cho tới khi bạn quyết
            </Text>
          </div>

          {/* Đỏ ở thẻ này là màu TRẠNG THÁI — khớp badge "bị phản đối" trong danh
              sách và chip đỏ ở Lịch sử. Nút thì mang nghĩa riêng của nó: giữ
              nguyên là kết cục bình thường nên tô brand, còn đỏ để dành cho đúng
              cái cửa phá huỷ. Trước đây ngược lại, đỏ đặc nằm trên hành động an
              toàn còn hành động huỷ thì chỉ có viền mờ. */}
          <Group gap="xs" grow>
            <Button
              size="sm"
              radius="xl"
              loading={confirm.isPending}
              onClick={() => confirm.mutate(p.id)}
            >
              Giữ nguyên
            </Button>
            {/* Huỷ cần lý do, mà ô nhập lý do nằm ở modal bên Lịch sử — dẫn sang
                đó thay vì dựng thêm một modal thứ hai làm cùng việc. */}
            <Button
              component={Link}
              to={`/r/${roomId}/history?state=disputed`}
              size="sm"
              radius="xl"
              variant="outline"
              color="red.8"
            >
              Xem để huỷ
            </Button>
          </Group>

          {confirm.isError && <Text size="xs" c="red.8">Chưa gửi được. Thử lại nhé.</Text>}

          {rest > 0 && (
            <Anchor component={Link} to={`/r/${roomId}/history?state=disputed`} size="xs" fw={600}>
              Còn {rest} bản ghi treo khác
            </Anchor>
          )}
        </Stack>
      </Alert>
    </Collapse>
  )
}
