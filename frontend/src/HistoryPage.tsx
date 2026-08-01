import { Chip, Group, Skeleton, Stack, Switch, Text, Timeline } from '@mantine/core'
import { useState } from 'react'
import { useParams } from 'react-router'

import { monthKey, monthLabel } from './format'
import { useAuthUser, type Purchase } from './pocketbase'
import { PurchaseRow, VoidModal, mergeJustVoided, useVoidFlow } from './purchases'
import { useHistory, useMemberships, useRoom } from './queries'

const ALL = 'all'

export function HistoryPage() {
  const { roomId = '' } = useParams()
  const [withVoided, setWithVoided] = useState(false)
  const [who, setWho] = useState<string>(ALL)
  const voidFlow = useVoidFlow()

  const user = useAuthUser()
  const { data: room } = useRoom(roomId)
  const { data: memberships } = useMemberships(roomId)
  const { data: purchases, isPending } = useHistory(roomId, withVoided)
  const bottleLabel = room?.settings?.bottleLabel || 'bình'
  const myMembership = memberships?.find((m) => m.user === user?.id)

  if (isPending) return <Skeleton h={280} radius="md" />

  const shown = mergeJustVoided(purchases ?? [], voidFlow.justVoided).filter(
    (p) => who === ALL || p.credited_to.includes(who),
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
          <Chip value={ALL} size="sm">
            Tất cả
          </Chip>
          {memberships?.map((m) => (
            <Chip key={m.id} value={m.id} size="sm">
              {m.display_name}
            </Chip>
          ))}
        </Group>
      </Chip.Group>

      {groups.length === 0 ? (
        <Text size="sm" c="dimmed">
          Chưa có lần mua nào được ghi nhận.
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
