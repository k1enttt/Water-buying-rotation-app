import {
  Affix,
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
        <ConfirmCard
          roomId={roomId}
          purchases={awaiting ?? []}
          bottleLabel={bottleLabel}
          autoConfirmHours={room?.settings?.autoConfirmHours}
        />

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
          <IdleCard onRecord={() => setSheetOpen(true)} />
        )}

        {!!next?.queue?.length && (
          <Group justify="space-between">
            <Text size="sm" c="dimmed">
              Tiếp theo
            </Text>
            <Avatar.Group spacing="xs">
              {/* key theo vị trí chứ không theo membershipId: ledger.Queue mô phỏng
                  từng lượt một, nên người đang thiếu nhiều có thể được chọn hai lần
                  trong ba lượt tới. Lặp là đúng nghiệp vụ — đây là hàng dự đoán có
                  thứ tự, vị trí mới là danh tính. */}
              {next.queue.map((q, i) => (
                <Avatar key={i} name={q.displayName} color="initials" size="sm" />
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
                  myMembershipId={myMembership?.id ?? ''}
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

/**
 * Giọt nước trong logo, tràn mép phải để góc đó khỏi trống.
 *
 * Lấy màu theo `currentColor` nên thẻ tô đặc thì nó là vệt trắng mờ, thẻ câm màu
 * thì là vệt xám mờ — cùng một hình, không cần hai bản. Ở nền brand, trắng 14%
 * làm nền chỗ đó sáng lên thành #3e5ffc, chữ trắng vẫn còn 4.9:1 nên vẫn qua AA
 * kể cả khi chữ đè lên hoạ tiết. aria-hidden vì nó thuần trang trí.
 */
function DropletMotif({ opacity }: { opacity: number }) {
  return (
    <Box
      component="svg"
      viewBox="0 0 512 512"
      aria-hidden
      pos="absolute"
      style={{ right: -38, top: -54, width: 214, pointerEvents: 'none' }}
    >
      <path
        fill="currentColor"
        opacity={opacity}
        d="M256 104c-8 0-15 4-19 11-13 21-42 71-58 108-11 26-17 48-17 68 0 52 42 94 94 94s94-42 94-94c0-20-6-42-17-68-16-37-45-87-58-108-4-7-11-11-19-11z"
      />
    </Box>
  )
}

/**
 * Không ai đủ điều kiện mua (§5.4 E28).
 *
 * Giữ nguyên hình dạng thẻ Tới lượt, chỉ câm màu. Nó đang trả lời ĐÚNG câu hỏi
 * mà thẻ kia trả lời và nằm đúng vị trí đó — vẽ thành một dải cảnh báo phẳng thì
 * mắt đang quen tìm khối lớn ở chỗ này sẽ hụt.
 */
function IdleCard({ onRecord }: { onRecord: () => void }) {
  return (
    <Card withBorder padding="lg" radius="md" pos="relative" style={{ overflow: 'hidden' }}>
      <DropletMotif opacity={0.06} />

      <Box pos="relative">
        <Text fz={11} fw={700} tt="uppercase" lts={1.2} c="dimmed">
          Tới lượt
        </Text>
        <Text fz={31} fw={800} lh={1.1}>
          Chưa ai
        </Text>
        <Text size="sm" c="dimmed">
          cả phòng đang để “đang vắng”
        </Text>

        <Button variant="outline" radius="xl" fullWidth mt="md" onClick={onRecord}>
          Tôi mua giúp
        </Button>
      </Box>
    </Card>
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
  const detail = `đang ${shortfallPhrase(shortfall, bottleLabel)}`

  // Thẻ này là câu trả lời cho mục tiêu M1 — "đến lượt ai" trong dưới một giây —
  // nên nó là thứ DUY NHẤT trên Trang chủ được tô đặc. Bảng màu đơn sắc không có
  // màu thứ hai để hút mắt, độ đặc là thứ còn lại để nói "đọc tôi trước".
  //
  // Tên người là chữ to nhất thẻ, không phải cụm "Tới lượt": câu hỏi cần trả lời
  // là "ai", chứ không phải "chuyện gì".
  return (
    <Card
      padding="lg"
      radius="md"
      bg="var(--mantine-primary-color-filled)"
      c="white"
      pos="relative"
      style={{ overflow: 'hidden' }}
    >
      <DropletMotif opacity={0.14} />

      <Box pos="relative">
        <Text fz={11} fw={700} tt="uppercase" lts={1.2} c="brand.2">
          Tới lượt
        </Text>
        <Text fz={31} fw={800} lh={1.1} truncate>
          {isYou ? 'Bạn' : displayName}
        </Text>
        <Text size="sm" c="brand.2">
          {detail}
        </Text>

        <Stack gap="xs" mt="md">
          {/* Huých gửi thông báo đẩy thật — nó là hành động, không phải lối thoát.
              Trước đây vẽ bằng variant="subtle" nên ra chữ brand[9] gần như đen,
              không ai nhận ra bấm được. */}
          {!isYou && (
            <Button
              variant="white"
              radius="xl"
              fullWidth
              leftSection={<IconHandClick size={18} />}
              onClick={onNudge}
            >
              Huých {displayName}
            </Button>
          )}
          <Button
            // Còn mình Vì sao thì cho nó viền để không thành một dòng chữ lạc lõng.
            variant={isYou ? 'outline' : 'subtle'}
            color="white"
            radius="xl"
            fullWidth
            onClick={onWhy}
          >
            Vì sao?
          </Button>
        </Stack>
      </Box>
    </Card>
  )
}
