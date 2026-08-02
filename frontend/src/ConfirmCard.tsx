import { Alert, Anchor, Button, Card, Collapse, Group, Stack, Text } from '@mantine/core'
import { useRef } from 'react'
import { Link } from 'react-router'

import { formatWhen } from './format'
import type { Purchase } from './pocketbase'
import { useConfirmPurchase, useDisputePurchase } from './queries'

/** Khớp defaultAutoConfirmHours ở backend/internal/api/confirm.go. */
const DEFAULT_AUTO_CONFIRM_HOURS = 12

/**
 * "Người ta ghi rằng bạn đã mua — đúng không?" (§5.3 E22)
 *
 * Đặt ngay đầu Trang chủ chứ không giấu trong hộp thư: đây là câu hỏi đang chờ
 * bạn trả lời, không phải tin tức để đọc lúc rảnh. Và im lặng ở đây có hậu quả —
 * quá hạn thì hệ thống tự tính là đúng — nên phải nói ra điều đó ngay trên thẻ.
 *
 * Thẻ hỏi về ĐÚNG MỘT bản ghi, không liệt kê cả danh sách. Hai lý do: một câu
 * hỏi có/không thì trả lời được ngay, còn một danh sách thì phải đọc hết mới
 * biết bắt đầu từ đâu; và thẻ này nằm trên cùng Trang chủ nên nó dài ra bao
 * nhiêu là đẩy phần còn lại xuống bấy nhiêu. Còn dư thì dẫn sang Lịch sử.
 */
export function ConfirmCard({
  roomId,
  purchases,
  bottleLabel,
  autoConfirmHours,
}: {
  roomId: string
  purchases: Purchase[]
  bottleLabel: string
  autoConfirmHours?: number
}) {
  const confirm = useConfirmPurchase(roomId)
  const dispute = useDisputePurchase(roomId)
  const failed = confirm.error ?? dispute.error

  // Danh sách sắp giảm dần theo thời gian, nên phần tử cuối là bản ghi cũ nhất —
  // cũng là bản gần hạn tự xác nhận nhất. Hỏi cái đó trước.
  const current = purchases[purchases.length - 1] ?? null

  // Giữ lại bản ghi vừa trả lời để còn thứ mà vẽ TRONG LÚC thẻ đang thu lại. Trả
  // null ngay khi danh sách rỗng thì thẻ biến mất tức thì, không kịp có hiệu ứng
  // nào, và phần bên dưới giật lên một nhịp.
  const lastRef = useRef<Purchase | null>(null)
  if (current) lastRef.current = current
  const p = current ?? lastRef.current

  if (!p) return null

  const rest = Math.max(purchases.length - 1, 0)
  const author = p.expand?.created_by?.display_name ?? 'Ai đó'
  const hours = autoConfirmHours ?? DEFAULT_AUTO_CONFIRM_HOURS
  const busy = confirm.isPending || dispute.isPending

  return (
    // Collapse thu cả chiều cao lẫn độ mờ, nên phần bên dưới trượt theo thay vì
    // nhảy. Cũng chính nó lo lượt hiện ra khi có thông báo mới đẩy lên.
    <Collapse expanded={!!current} transitionDuration={240}>
      <Card withBorder padding="md" bg="var(--mantine-color-yellow-light)">
        {/* key theo id: trả lời xong bản này thì câu hỏi kế tiếp là một khối mới,
            React dựng lại nên hiệu ứng fade chạy lại từ đầu. */}
        <Stack gap="xs" key={p.id} className="app-fade-in">
          {/* Hỏi thẳng thay vì tường thuật. "X ghi nhận bạn đã mua 1 bình" là câu
              kể, người đọc phải tự dịch sang câu hỏi rồi mới trả lời được. */}
          <div>
            <Text fz="md" fw={600}>
              Bạn có mua {p.quantity} {bottleLabel}?
            </Text>
            <Text size="xs" c="dimmed">
              {formatWhen(p.occurred_at)} · {author} ghi hộ
              {p.note && ` · ${p.note}`}
            </Text>
          </div>

          <Group gap="xs" grow>
            <Button
              size="sm"
              radius="xl"
              loading={confirm.isPending}
              disabled={busy}
              onClick={() => confirm.mutate(p.id)}
            >
              Đúng rồi
            </Button>
            <Button
              size="sm"
              radius="xl"
              variant="outline"
              loading={dispute.isPending}
              disabled={busy}
              onClick={() => dispute.mutate(p.id)}
            >
              Không phải tôi
            </Button>
          </Group>

          {failed && <Alert color="red">Chưa gửi được. Thử lại nhé.</Alert>}

          <Text size="xs" c="dimmed">
            Im lặng {hours} giờ thì tự tính là đúng.
          </Text>

          {rest > 0 && (
            <Anchor component={Link} to={`/r/${roomId}/history?state=pending`} size="xs" fw={600}>
              Còn {rest} bản ghi khác chờ bạn
            </Anchor>
          )}
        </Stack>
      </Card>
    </Collapse>
  )
}
