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

import { ConfirmCard } from './ConfirmCard'
import { DisputedBanner } from './DisputedBanner'
import { NudgeModal } from './NudgeModal'
import { PushPrompt } from './PushPrompt'
import { RecordPurchaseSheet } from './RecordPurchaseSheet'
import { TAB_BAR_HEIGHT } from './Shell'
import { WhyModal } from './WhyModal'
import { shortfallPhrase } from './format'
import { useAuthUser } from './pocketbase'
import { PurchaseRow, VoidModal, mergeJustVoided, useVoidFlow } from './purchases'
import { canAskForPush } from './push'
import {
  useAwaitingMe,
  useDisputed,
  useMemberships,
  useNextBuyer,
  useRecentPurchases,
  useRoom,
} from './queries'

export function HomePage() {
  const { roomId = '' } = useParams()
  const user = useAuthUser()
  const [sheetOpen, setSheetOpen] = useState(false)
  const [whyOpen, setWhyOpen] = useState(false)
  const [nudgeTarget, setNudgeTarget] = useState<{
    membershipId: string
    displayName: string
  } | null>(null)
  const [askPush, setAskPush] = useState(false)
  const voidFlow = useVoidFlow()
  const isDesktop = useMediaQuery('(min-width: 48em)')

  const { data: room } = useRoom(roomId)
  const { data: next, isPending: nextPending } = useNextBuyer(roomId)
  const { data: memberships } = useMemberships(roomId)
  const { data: purchases } = useRecentPurchases(roomId)

  const bottleLabel = room?.settings?.bottleLabel || 'bình'
  const myMembership = memberships?.find((m) => m.user === user?.id)
  const recent = mergeJustVoided(purchases?.items ?? [], voidFlow.justVoided)
  const { data: awaiting } = useAwaitingMe(roomId, myMembership?.id ?? '')
  const isAdmin = myMembership?.role === 'admin'
  const { data: disputed } = useDisputed(roomId, isAdmin)

  return (
    <>
      <Stack gap="md">
        {/* Trên cùng: có câu hỏi đang chờ bạn thì nó quan trọng hơn cả việc tới
            lượt ai, vì im lặng ở đây cũng là một câu trả lời. */}
        <ConfirmCard roomId={roomId} purchases={awaiting ?? []} bottleLabel={bottleLabel} />

        {/* Chỉ admin thấy: người khác có nhìn cũng không làm gì được, hiện ra chỉ
            là một cảnh báo đỏ không có lối thoát. */}
        {isAdmin && (
          <DisputedBanner roomId={roomId} purchases={disputed ?? []} bottleLabel={bottleLabel} />
        )}

        {nextPending ? (
          <Skeleton h={96} radius="md" />
        ) : next?.next ? (
          <TurnCard
            displayName={next.next.displayName}
            isYou={next.next.isYou}
            shortfall={next.next.shortfallBottles}
            bottleLabel={bottleLabel}
            onWhy={() => setWhyOpen(true)}
            onNudge={() =>
              setNudgeTarget({
                membershipId: next.next!.membershipId,
                displayName: next.next!.displayName,
              })
            }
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
        {recent.length ? (
          <Timeline bulletSize={10} lineWidth={1}>
            {recent.map((p) => (
              <Timeline.Item key={p.id}>
                {/* Cùng một dòng với màn Lịch sử, kèm menu hủy: ghi nhầm hay được
                    phát hiện ngay tại đây chứ không phải sau khi đổi tab. */}
                <PurchaseRow
                  purchase={p}
                  bottleLabel={bottleLabel}
                  roomId={roomId}
                  isAdmin={myMembership?.role === 'admin'}
                  onVoid={() => voidFlow.open(p)}
                />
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
            <Button
              radius="xl"
              size="md"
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
        // Xin quyền thông báo SAU lần ghi nhận đầu tiên chứ không phải lúc mở
        // app: lúc này người dùng đã hiểu app dùng để làm gì (§11.3).
        onRecorded={() => setAskPush(canAskForPush())}
      />

      <NudgeModal
        roomId={roomId}
        target={nudgeTarget}
        onClose={() => setNudgeTarget(null)}
      />

      <PushPrompt opened={askPush} onClose={() => setAskPush(false)} />

      <WhyModal
        opened={whyOpen}
        onClose={() => setWhyOpen(false)}
        data={next}
        bottleLabel={bottleLabel}
      />

      <VoidModal
        roomId={roomId}
        purchase={voidFlow.target}
        onClose={voidFlow.close}
        onVoided={voidFlow.onVoided}
      />
    </>
  )
}

function TurnCard({
  displayName,
  isYou,
  shortfall,
  bottleLabel,
  onWhy,
  onNudge,
}: {
  displayName: string
  isYou: boolean
  shortfall: number
  bottleLabel: string
  onWhy: () => void
  onNudge: () => void
}) {
  // Giọng điệu không phán xét: "đang thiếu" chứ không phải "đang nợ" (§10.3).
  const detail = `${isYou ? 'Bạn' : displayName} đang ${shortfallPhrase(shortfall, bottleLabel)}`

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

      <Group mt="sm" gap="xs">
        <Button variant="outline" size="sm" radius="xl" onClick={onWhy}>
          Vì sao? →
        </Button>
        {/* Huých chỉ hiện khi không phải lượt mình. */}
        {!isYou && (
          <Button
            variant="subtle"
            size="sm"
            radius="xl"
            leftSection={<IconHandClick size={16} />}
            onClick={onNudge}
          >
            Huých {displayName}
          </Button>
        )}
      </Group>
    </Card>
  )
}
