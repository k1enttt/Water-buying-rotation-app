import {
  Affix,
  Alert,
  Avatar,
  Box,
  Button,
  Card,
  Group,
  Skeleton,
  Stack,
  Text,
  Timeline,
} from '@mantine/core'
import { useMediaQuery } from '@mantine/hooks'
import { IconCheck, IconHandClick } from '@tabler/icons-react'
import { useState } from 'react'
import { useParams } from 'react-router'

import { RecordPurchaseSheet } from './RecordPurchaseSheet'
import { TAB_BAR_HEIGHT } from './Shell'
import { useAuthUser, type Purchase } from './pocketbase'
import { useMemberships, useNextBuyer, useRecentPurchases, useRoom } from './queries'

/** formatWhen đổi mốc thời gian sang cách nói của người Việt trong mockup. */
function formatWhen(iso: string): string {
  const at = new Date(iso.replace(' ', 'T'))
  const clock = at.toLocaleTimeString('vi-VN', { hour: '2-digit', minute: '2-digit' })
  const days = Math.floor((startOfDay(new Date()) - startOfDay(at)) / 86_400_000)
  if (days === 0) return `hôm nay ${clock}`
  if (days === 1) return `hôm qua ${clock}`
  return at.toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit' })
}

function startOfDay(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
}

export function HomePage() {
  const { roomId = '' } = useParams()
  const user = useAuthUser()
  const [sheetOpen, setSheetOpen] = useState(false)
  const isDesktop = useMediaQuery('(min-width: 48em)')

  const { data: room } = useRoom(roomId)
  const { data: next, isPending: nextPending } = useNextBuyer(roomId)
  const { data: memberships } = useMemberships(roomId)
  const { data: purchases } = useRecentPurchases(roomId)

  const bottleLabel = room?.settings?.bottleLabel || 'bình'
  const myMembership = memberships?.find((m) => m.user === user?.id)
  const nameOf = new Map(memberships?.map((m) => [m.id, m.display_name]))

  return (
    <>
      <Stack gap="md">
        {nextPending ? (
          <Skeleton h={96} radius="md" />
        ) : next?.next ? (
          <TurnCard
            displayName={next.next.displayName}
            isYou={next.next.isYou}
            shortfall={next.next.shortfallBottles}
            bottleLabel={bottleLabel}
          />
        ) : (
          <Alert color="yellow">
            Không ai đang rảnh để mua. Ai giúp được thì bấm “Tôi vừa mua”.
          </Alert>
        )}

        {!!next?.queue?.length && (
          <Group justify="space-between">
            <Text size="sm" c="dimmed">
              Tiếp theo
            </Text>
            <Avatar.Group spacing="xs">
              {next.queue.map((q) => (
                <Avatar key={q.membershipId} name={q.displayName} color="initials" size="sm" />
              ))}
            </Avatar.Group>
          </Group>
        )}

        {isDesktop && (
          <Button size="lg" leftSection={<IconCheck size={20} />} onClick={() => setSheetOpen(true)}>
            Tôi vừa mua nước
          </Button>
        )}

        <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="xs">
          Gần đây
        </Text>
        {purchases?.items.length ? (
          <Timeline bulletSize={10} lineWidth={1}>
            {purchases.items.map((p) => (
              <Timeline.Item key={p.id}>
                <Text size="sm">{describePurchase(p, nameOf, bottleLabel)}</Text>
                <Text size="xs" c="dimmed">
                  {formatWhen(p.occurred_at)}
                  {p.status === 'pending' && ' · chờ xác nhận'}
                </Text>
              </Timeline.Item>
            ))}
          </Timeline>
        ) : (
          <Text size="sm" c="dimmed">
            Chưa có lần mua nào được ghi nhận.
          </Text>
        )}
      </Stack>

      {/* Nút nổi neo trên thanh tab để luôn trong tầm ngón cái. Affix không nhận
          breakpoint nên trên desktop dựng nút thường ở trên thay vì ép Affix. */}
      {!isDesktop && (
        <>
          <Box
            pos="fixed"
            left={0}
            right={0}
            bottom={TAB_BAR_HEIGHT}
            h={34}
            style={{
              pointerEvents: 'none',
              background: 'linear-gradient(transparent, var(--mantine-color-body))',
            }}
          />
          <Affix position={{ bottom: TAB_BAR_HEIGHT + 12, right: 12 }}>
            {/* h=44 là sàn vùng chạm theo §10.3; size="md" của Mantine chỉ cho
                42px nên phải đặt tay. */}
            <Button
              radius="xl"
              size="md"
              h={44}
              leftSection={<IconCheck size={18} />}
              onClick={() => setSheetOpen(true)}
            >
              Tôi vừa mua
            </Button>
          </Affix>
        </>
      )}

      <RecordPurchaseSheet
        opened={sheetOpen}
        onClose={() => setSheetOpen(false)}
        roomId={roomId}
        bottleLabel={bottleLabel}
        memberships={memberships ?? []}
        myMembershipId={myMembership?.id ?? ''}
      />
    </>
  )
}

function TurnCard({
  displayName,
  isYou,
  shortfall,
  bottleLabel,
}: {
  displayName: string
  isYou: boolean
  shortfall: number
  bottleLabel: string
}) {
  // Giọng điệu không phán xét: "đang thiếu" chứ không phải "đang nợ" (§10.3).
  const detail =
    shortfall > 0
      ? `${isYou ? 'Bạn' : displayName} đang thiếu ${shortfall} ${bottleLabel}`
      : shortfall < 0
        ? `${isYou ? 'Bạn' : displayName} đã mua dư ${-shortfall} ${bottleLabel}`
        : `${isYou ? 'Bạn' : displayName} đang đúng phần`

  return (
    <Card withBorder padding="md" bg={isYou ? 'var(--mantine-primary-color-light)' : undefined}>
      <Group>
        <Avatar name={displayName} color="initials" size="lg" />
        <div style={{ flex: 1 }}>
          <Text fw={700} fz="lg">
            {isYou ? 'Tới lượt bạn' : `Tới lượt ${displayName}`}
          </Text>
          <Text size="sm" c="dimmed">
            {detail}
          </Text>
        </div>
      </Group>

      {/* Huých chỉ hiện khi không phải lượt mình. Chưa có thông báo đẩy nên đẩy
          thẳng một câu ra nhóm chat — đúng đường lui mà đặc tả §11.2 đã tính. */}
      {!isYou && (
        <Button
          mt="sm"
          variant="light"
          size="sm"
          radius="xl"
          h={44}
          leftSection={<IconHandClick size={16} />}
          onClick={() => {
            const text = `Tới lượt ${displayName} mua nước rồi nha 💧`
            if (navigator.share) void navigator.share({ text })
            else void navigator.clipboard.writeText(text)
          }}
        >
          Huých {displayName}
        </Button>
      )}
    </Card>
  )
}

function describePurchase(p: Purchase, nameOf: Map<string, string>, bottleLabel: string): string {
  const names = (p.expand?.credited_to ?? []).map((m) => m.display_name)
  const who = names.length ? names.join(' + ') : (nameOf.get(p.credited_to[0]) ?? 'Ai đó')
  return `${who} mua ${p.quantity} ${bottleLabel}`
}
