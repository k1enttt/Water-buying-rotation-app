import { Chip, Group, Skeleton, Stack, Switch, Text, Timeline } from '@mantine/core'
import { useState } from 'react'
import { useParams, useSearchParams } from 'react-router'

import { monthKey, monthLabel } from './format'
import { useAuthUser, type Purchase } from './pocketbase'
import { PurchaseRow, VoidModal, mergeJustVoided, useVoidFlow } from './purchases'
import { useHistory, useMemberships, useRoom } from './queries'

const ALL = 'all'

/** Trạng thái lọc được. Giá trị đi thẳng vào URL nên đặt tên bằng tiếng Anh. */
const STATES = [
  { value: 'pending', label: 'Chờ xác nhận', color: 'yellow' },
  { value: 'disputed', label: 'Bị phản đối', color: 'red' },
] as const

export function HistoryPage() {
  const { roomId = '' } = useParams()
  const [withVoided, setWithVoided] = useState(false)
  const [who, setWho] = useState<string>(ALL)
  const voidFlow = useVoidFlow()

  // Trạng thái nằm ở URL chứ không ở useState: thẻ "Chờ bạn xác nhận" bên Trang
  // chủ dẫn thẳng tới ?state=pending, và người dùng bấm quay lại thì về đúng bộ
  // lọc cũ thay vì nhảy về "Tất cả".
  const [params, setParams] = useSearchParams()
  const state = params.get('state') ?? ALL

  const user = useAuthUser()
  const { data: room } = useRoom(roomId)
  const { data: memberships } = useMemberships(roomId)
  const { data: purchases, isPending } = useHistory(roomId, withVoided)
  const bottleLabel = room?.settings?.bottleLabel || 'bình'
  const myMembership = memberships?.find((m) => m.user === user?.id)

  if (isPending) return <Skeleton h={280} radius="md" />

  const all = mergeJustVoided(purchases ?? [], voidFlow.justVoided)

  // Đếm trên toàn bộ danh sách chứ không trên phần đang lọc, để con số trên chip
  // không đổi theo chính bộ lọc mà nó đại diện.
  const counts = Object.fromEntries(
    STATES.map((s) => [s.value, all.filter((p) => p.status === s.value).length]),
  )

  const shown = all.filter(
    (p) =>
      (who === ALL || p.credited_to.includes(who)) && (state === ALL || p.status === state),
  )

  // Gom theo tháng. Danh sách đã sắp giảm dần nên chỉ cần cắt khi đổi tháng.
  const groups: { label: string; items: Purchase[] }[] = []
  for (const p of shown) {
    const key = monthKey(p.occurred_at)
    const last = groups.at(-1)
    if (last && monthKey(last.items[0].occurred_at) === key) last.items.push(p)
    else groups.push({ label: monthLabel(p.occurred_at), items: [p] })
  }

  return (
    <Stack gap="md">
      <Chip.Group value={who} onChange={(v) => setWho(v as string)}>
        <Group gap="xs">
          <Chip value={ALL} size="sm" icon={<></>}>
            Tất cả
          </Chip>
          {memberships?.map((m) => (
            <Chip key={m.id} value={m.id} size="sm" icon={<></>}>
              {m.display_name}
            </Chip>
          ))}
        </Group>
      </Chip.Group>

      {/* Hàng chip trạng thái chỉ hiện khi phòng thật sự có bản ghi ở trạng thái
          đó. Phòng đang yên ổn thì không việc gì phải nhìn thấy hai bộ lọc rỗng. */}
      {STATES.some((s) => counts[s.value] > 0) && (
        <Chip.Group
          value={state}
          onChange={(v) =>
            setParams(v === ALL ? {} : { state: v as string }, { replace: true })
          }
        >
          <Group gap="xs">
            <Chip value={ALL} size="sm" icon={<></>}>
              Mọi trạng thái
            </Chip>
            {STATES.filter((s) => counts[s.value] > 0).map((s) => (
              <Chip key={s.value} value={s.value} size="sm" color={s.color} icon={<></>}>
                {s.label} · {counts[s.value]}
              </Chip>
            ))}
          </Group>
        </Chip.Group>
      )}

      {groups.length === 0 ? (
        <Text size="sm" c="dimmed">
          {all.length
            ? 'Không có bản ghi nào khớp bộ lọc.'
            : 'Chưa có lần mua nào được ghi nhận.'}
        </Text>
      ) : (
        groups.map((g) => (
          <div key={g.label}>
            <Text size="xs" tt="uppercase" c="dimmed" fw={700} mb="xs">
              {g.label}
            </Text>
            <Timeline bulletSize={10} lineWidth={1}>
              {g.items.map((p) => (
                <Timeline.Item key={p.id}>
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
          </div>
        ))
      )}

      <Switch
        mt="md"
        label="Hiện cả bản ghi đã hủy"
        checked={withVoided}
        onChange={(e) => setWithVoided(e.currentTarget.checked)}
      />

      <VoidModal
        roomId={roomId}
        purchase={voidFlow.target}
        onClose={voidFlow.close}
        onVoided={voidFlow.onVoided}
      />
    </Stack>
  )
}
