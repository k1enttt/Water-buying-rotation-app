import { Alert, Button, Card, Group, Stack, Text } from '@mantine/core'
import { IconCheck, IconQuestionMark } from '@tabler/icons-react'

import { formatWhen } from './format'
import type { Purchase } from './pocketbase'
import { useConfirmPurchase, useDisputePurchase } from './queries'

/**
 * "Người ta ghi rằng bạn đã mua — đúng không?" (§5.3 E22)
 *
 * Đặt ngay đầu Trang chủ chứ không giấu trong hộp thư: đây là câu hỏi đang chờ
 * bạn trả lời, không phải tin tức để đọc lúc rảnh. Và im lặng ở đây có hậu quả —
 * quá `autoConfirmHours` thì hệ thống tự tính là đúng — nên phải nói ra điều đó
 * ngay trên thẻ, không để người dùng phát hiện sau.
 */
export function ConfirmCard({
  roomId,
  purchases,
  bottleLabel,
}: {
  roomId: string
  purchases: Purchase[]
  bottleLabel: string
}) {
  const confirm = useConfirmPurchase(roomId)
  const dispute = useDisputePurchase(roomId)
  const failed = confirm.error ?? dispute.error

  if (!purchases.length) return null

  return (
    <Card withBorder padding="md" bg="var(--mantine-color-yellow-light)">
      <Stack gap="sm">
        <Text size="xs" tt="uppercase" fw={700} c="dimmed">
          Chờ bạn xác nhận
        </Text>

        {purchases.map((p) => (
          <Stack key={p.id} gap={6}>
            <div>
              <Text size="sm" fw={600}>
                {p.expand?.created_by?.display_name ?? 'Ai đó'} ghi nhận bạn đã mua {p.quantity}{' '}
                {bottleLabel}
              </Text>
              <Text size="xs" c="dimmed">
                {formatWhen(p.occurred_at)}
                {p.note && ` · ${p.note}`}
              </Text>
            </div>
            <Group gap="xs">
              <Button
                size="xs"
                radius="xl"
                leftSection={<IconCheck size={14} />}
                loading={confirm.isPending && confirm.variables === p.id}
                onClick={() => confirm.mutate(p.id)}
              >
                Đúng rồi
              </Button>
              <Button
                size="xs"
                radius="xl"
                variant="outline"
                leftSection={<IconQuestionMark size={14} />}
                loading={dispute.isPending && dispute.variables === p.id}
                onClick={() => dispute.mutate(p.id)}
              >
                Không phải tôi
              </Button>
            </Group>
          </Stack>
        ))}

        {failed && <Alert color="red">Chưa gửi được. Thử lại nhé.</Alert>}

        <Text size="xs" c="dimmed">
          Không trả lời cũng không sao — sau ít giờ hệ thống tự tính là đúng. Bấm “Không phải tôi”
          thì lần mua này được treo lại cho tới khi admin của phòng xem xong.
        </Text>
      </Stack>
    </Card>
  )
}
