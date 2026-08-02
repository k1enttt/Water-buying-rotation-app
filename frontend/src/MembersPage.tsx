import {
  ActionIcon,
  Avatar,
  Badge,
  Card,
  Group,
  Progress,
  Skeleton,
  Stack,
  Text,
} from '@mantine/core'
import { IconChevronDown, IconChevronUp } from '@tabler/icons-react'
import { useParams } from 'react-router'

import { shortfallPhrase } from './format'
import { useHistory, useNextBuyer, useRoom, useSwapRotation } from './queries'

/**
 * Màn 11. Không gọi thêm gì cho phần chính: route /next đã trả standings theo
 * đúng thứ tự vòng, kèm số bình và số bình thiếu đã quy đổi sẵn.
 *
 * Thanh ngang là SỐ BÌNH ĐÃ MUA chứ không phải điểm cân bằng — dễ hiểu hơn hẳn,
 * và điểm cân bằng nói bằng chữ ở bên phải.
 */
export function MembersPage() {
  const { roomId = '' } = useParams()
  const { data: room } = useRoom(roomId)
  const { data: next, isPending } = useNextBuyer(roomId)
  const { data: purchases } = useHistory(roomId, false)
  const swap = useSwapRotation(roomId)

  if (isPending) return <Skeleton h={280} radius="md" />

  const bottleLabel = room?.settings?.bottleLabel || 'bình'
  const standings = next?.standings ?? []
  const most = Math.max(1, ...standings.map((s) => s.purchaseCount))

  const now = new Date()
  const thisMonth = (purchases ?? []).filter((p) => {
    const at = new Date(p.occurred_at.replace(' ', 'T'))
    return at.getMonth() === now.getMonth() && at.getFullYear() === now.getFullYear()
  })
  const bottlesThisMonth = thisMonth.reduce((n, p) => n + p.quantity, 0)
  const hardest = standings.reduce(
    (best, s) => (s.purchaseCount > (best?.purchaseCount ?? -1) ? s : best),
    standings[0],
  )

  return (
    <Stack gap="sm">
      {standings.map((s, i) => (
        // Nền vàng nhạt chứ không phải viền vàng. Viền mảnh trên thẻ trắng buộc
        // phải dùng amber sẫm mới đủ tương phản, mà amber sẫm là màu nâu — đặt
        // cạnh badge vàng kim thì đọc ra hai màu khác nhau chứ không phải một
        // màu đậm nhạt. Nền pha loãng giữ được đúng một amber trên màn hình.
        <Card
          key={s.membershipId}
          withBorder
          padding="sm"
          bg={
            s.membershipId === next?.next?.membershipId
              ? 'var(--mantine-color-amber-light)'
              : undefined
          }
        >
          <Group justify="space-between" wrap="nowrap">
            <Group gap="sm" wrap="nowrap" style={{ flex: 1, minWidth: 0 }}>
              <Avatar name={s.displayName} color="initials" size="sm" />
              <Text size="sm" fw={600} truncate>
                {s.isYou ? `${s.displayName} (bạn)` : s.displayName}
              </Text>
              {/* Ghim sắc độ 4: `color="amber"` sẽ đi qua biến -filled và ăn theo
                  primaryShade, tức ra amber[9] nâu sẫm chứ không phải màu đã chốt. */}
              {s.membershipId === next?.next?.membershipId && (
                <Badge size="xs" color="amber.4">
                  tới lượt
                </Badge>
              )}
              {!s.eligible && (
                <Badge size="xs" variant="default">
                  🏖 vắng mặt
                </Badge>
              )}
            </Group>
            <Group gap={2} wrap="nowrap">
              <ActionIcon
                variant="subtle"
                size="sm"
                disabled={i === 0 || swap.isPending}
                aria-label={`Đưa ${s.displayName} lên trên`}
                onClick={() =>
                  swap.mutate([
                    { id: s.membershipId, order: i + 1 },
                    { id: standings[i - 1].membershipId, order: i },
                  ])
                }
              >
                <IconChevronUp size={14} />
              </ActionIcon>
              <ActionIcon
                variant="subtle"
                size="sm"
                disabled={i === standings.length - 1 || swap.isPending}
                aria-label={`Đưa ${s.displayName} xuống dưới`}
                onClick={() =>
                  swap.mutate([
                    { id: s.membershipId, order: i + 1 },
                    { id: standings[i + 1].membershipId, order: i + 2 },
                  ])
                }
              >
                <IconChevronDown size={14} />
              </ActionIcon>
            </Group>
          </Group>

          <Group gap="sm" mt="xs" wrap="nowrap">
            <Progress
              value={(s.purchaseCount / most) * 100}
              color={s.membershipId === next?.next?.membershipId ? undefined : 'gray'}
              size="sm"
              style={{ flex: 1 }}
            />
            <Text size="xs" c="dimmed" w={104} ta="right">
              {s.purchaseCount} {bottleLabel} · {shortfallPhrase(s.shortfallBottles, '')}
            </Text>
          </Group>
        </Card>
      ))}

      <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="md">
        Tổng kết
      </Text>
      <Group justify="space-between">
        <Text size="sm" c="dimmed">
          Tháng này
        </Text>
        <Text size="sm" fw={700}>
          {bottlesThisMonth} {bottleLabel}
        </Text>
      </Group>
      {hardest && hardest.purchaseCount > 0 && (
        <Group justify="space-between">
          <Text size="sm" c="dimmed">
            Chăm nhất
          </Text>
          <Text size="sm" fw={700}>
            🏆 {hardest.displayName} · {hardest.purchaseCount} {bottleLabel}
          </Text>
        </Group>
      )}

      <Text size="xs" c="dimmed" mt="xs">
        Dùng mũi tên để đổi thứ tự vòng. Thứ tự chỉ dùng khi mọi người đang ngang nhau.
      </Text>
    </Stack>
  )
}
