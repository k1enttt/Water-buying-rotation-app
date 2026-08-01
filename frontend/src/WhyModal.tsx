import { Button, Divider, Group, List, Modal, Progress, Stack, Text } from '@mantine/core'
import { useNavigate, useParams } from 'react-router'

import { daysAgo, shortfallPhrase } from './format'
import type { NextResponse } from './pocketbase'

/**
 * Màn "Vì sao đến lượt X" (§4.6). Thuật toán bù trừ chỉ được tin nếu nó giải
 * thích được, nên đây không phải màn phụ.
 *
 * Không con số phân số nào lọt ra đây: backend đã quy đổi sẵn sang số bình, và
 * tiêu chí quyết định cũng do backend trả về chứ không suy đoán lại.
 */
export function WhyModal({
  opened,
  onClose,
  data,
  bottleLabel,
}: {
  opened: boolean
  onClose: () => void
  data: NextResponse | undefined
  bottleLabel: string
}) {
  const navigate = useNavigate()
  const { roomId = '' } = useParams()
  const next = data?.next

  const totalBottles = (data?.standings ?? []).reduce((n, s) => n + s.purchaseCount, 0)
  const most = Math.max(1, ...(data?.standings ?? []).map((s) => s.purchaseCount))

  return (
    <Modal
      opened={opened && !!next}
      onClose={onClose}
      title={next ? `Vì sao đến lượt ${next.isYou ? 'bạn' : next.displayName}?` : ''}
      centered
    >
      {next && (
        <Stack gap="sm">
          <Text size="xs" tt="uppercase" c="dimmed" fw={700}>
            {totalBottles} {bottleLabel} đã mua
          </Text>

          {data?.standings.map((s) => (
            <Group key={s.membershipId} gap="sm" wrap="nowrap">
              <Text size="xs" w={56} truncate>
                {s.displayName}
              </Text>
              <Progress
                value={(s.purchaseCount / most) * 100}
                color={s.membershipId === next.membershipId ? undefined : 'gray'}
                size="sm"
                style={{ flex: 1 }}
              />
              <Text size="xs" c="dimmed" w={92} ta="right">
                {s.purchaseCount} · {shortfallPhrase(s.shortfallBottles, '')}
              </Text>
            </Group>
          ))}

          <Divider />

          <List size="sm" spacing={4}>
            <List.Item>{criterionLine(data, bottleLabel)}</List.Item>
            <List.Item>{lastPurchaseLine(next.displayName, next.isYou, next.lastPurchasedAt)}</List.Item>
          </List>

          <Divider />

          <Group grow>
            <Button variant="default" onClick={() => navigate(`/r/${roomId}/history`)}>
              Xem lịch sử
            </Button>
            <Button variant="subtle" onClick={onClose}>
              Đóng
            </Button>
          </Group>
        </Stack>
      )}
    </Modal>
  )
}

function criterionLine(data: NextResponse, bottleLabel: string): string {
  const next = data.next!
  const who = next.isYou ? 'Bạn' : next.displayName
  switch (data.criterion) {
    case 'balance':
      return `${who} đang thiếu nhiều nhất phòng — ${shortfallPhrase(next.shortfallBottles, bottleLabel)}.`
    case 'last_purchased':
      return `${who} và người kế tiếp đang ngang nhau, nhưng ${next.isYou ? 'bạn' : who} lâu chưa mua hơn.`
    case 'rotation':
      // Chỉ những người đứng đầu hòa nhau, không phải cả phòng — người đã mua dư
      // vẫn có thể đang đứng ngoài cuộc đua này.
      return `Những người đang thiếu nhiều nhất đều ngang nhau, nên đi theo thứ tự vòng đã đặt.`
    case 'only_candidate':
      return `${who} là người duy nhất đang ở phòng.`
    default:
      return `${who} đang ${shortfallPhrase(next.shortfallBottles, bottleLabel)}.`
  }
}

function lastPurchaseLine(name: string, isYou: boolean, lastPurchasedAt: string): string {
  const who = isYou ? 'Bạn' : name
  const days = daysAgo(lastPurchasedAt)
  if (days === null) return `${who} chưa mua lần nào.`
  if (days === 0) return `${who} mua gần nhất hôm nay.`
  if (days === 1) return `${who} mua gần nhất hôm qua.`
  return `${who} mua gần nhất cách đây ${days} ngày.`
}
