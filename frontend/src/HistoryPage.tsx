import {
  ActionIcon,
  Alert,
  Badge,
  Button,
  Chip,
  Group,
  Menu,
  Modal,
  Skeleton,
  Stack,
  Switch,
  Text,
  Textarea,
  Timeline,
} from '@mantine/core'
import { IconDots, IconTrash } from '@tabler/icons-react'
import { useState } from 'react'
import { useParams } from 'react-router'

import { formatWhen, monthKey, monthLabel } from './format'
import type { Purchase } from './pocketbase'
import { useHistory, useMemberships, useRoom, useVoidPurchase } from './queries'

const ALL = 'all'

export function HistoryPage() {
  const { roomId = '' } = useParams()
  const [withVoided, setWithVoided] = useState(false)
  const [who, setWho] = useState<string>(ALL)
  const [voiding, setVoiding] = useState<Purchase | null>(null)

  const { data: room } = useRoom(roomId)
  const { data: memberships } = useMemberships(roomId)
  const { data: purchases, isPending } = useHistory(roomId, withVoided)
  const bottleLabel = room?.settings?.bottleLabel || 'bình'

  if (isPending) return <Skeleton h={280} radius="md" />

  const shown = (purchases ?? []).filter(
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
                    onVoid={() => setVoiding(p)}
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

      <VoidModal roomId={roomId} purchase={voiding} onClose={() => setVoiding(null)} />
    </Stack>
  )
}

function PurchaseRow({
  purchase,
  bottleLabel,
  onVoid,
}: {
  purchase: Purchase
  bottleLabel: string
  onVoid: () => void
}) {
  const voided = purchase.status === 'void'
  const names = (purchase.expand?.credited_to ?? []).map((m) => m.display_name)
  const author = purchase.expand?.created_by?.display_name

  // Người ghi khác người được tính lượt = ghi hộ, đáng nói ra để đối chiếu.
  const onBehalf = author && names.length === 1 && names[0] !== author

  return (
    <Group justify="space-between" wrap="nowrap" align="flex-start">
      <div style={{ flex: 1 }}>
        <Group gap="xs">
          <Text
            size="sm"
            fw={600}
            td={voided ? 'line-through' : undefined}
            c={voided ? 'dimmed' : undefined}
          >
            {names.join(' + ') || 'Ai đó'} · {purchase.quantity} {bottleLabel}
          </Text>
          {voided && <Badge size="xs" variant="default">đã hủy</Badge>}
          {purchase.status === 'pending' && (
            <Badge size="xs" variant="outline" color="yellow">
              chờ xác nhận
            </Badge>
          )}
          {purchase.status === 'disputed' && (
            <Badge size="xs" color="red">
              bị phản đối
            </Badge>
          )}
          {names.length > 1 && <Badge size="xs" variant="light">mua chung</Badge>}
        </Group>
        <Text size="xs" c="dimmed">
          {formatWhen(purchase.occurred_at)}
          {onBehalf && ` · ${author} ghi hộ`}
          {voided && purchase.void_reason && ` · ${purchase.void_reason}`}
        </Text>
      </div>

      {!voided && (
        <Menu position="bottom-end">
          <Menu.Target>
            <ActionIcon variant="subtle" c="dimmed" aria-label="Tùy chọn bản ghi">
              <IconDots size={16} />
            </ActionIcon>
          </Menu.Target>
          <Menu.Dropdown>
            <Menu.Item color="red" leftSection={<IconTrash size={14} />} onClick={onVoid}>
              Hủy bản ghi
            </Menu.Item>
          </Menu.Dropdown>
        </Menu>
      )}
    </Group>
  )
}

function VoidModal({
  roomId,
  purchase,
  onClose,
}: {
  roomId: string
  purchase: Purchase | null
  onClose: () => void
}) {
  const [reason, setReason] = useState('')
  const voidPurchase = useVoidPurchase(roomId)

  async function confirm() {
    if (!purchase) return
    await voidPurchase.mutateAsync({ id: purchase.id, reason: reason.trim() })
    setReason('')
    voidPurchase.reset()
    onClose()
  }

  function close() {
    setReason('')
    voidPurchase.reset()
    onClose()
  }

  return (
    <Modal opened={!!purchase} onClose={close} title="Hủy bản ghi này?" centered>
      <Stack gap="sm">
        <Text size="sm" c="dimmed">
          Bản ghi không bị xóa — nó ở lại lịch sử với dấu gạch ngang, kèm lý do bạn ghi bên dưới.
          Điểm cân bằng của cả phòng được tính lại như chưa từng có lần mua này.
        </Text>
        <Textarea
          label="Vì sao hủy?"
          placeholder="ghi nhầm người mua"
          autosize
          minRows={2}
          value={reason}
          onChange={(e) => setReason(e.currentTarget.value)}
          data-autofocus
        />
        {voidPurchase.isError && (
          <Alert color="red">
            {(voidPurchase.error as { message?: string })?.message ||
              'Hủy chưa được. Có thể đã quá hạn sửa — nhờ admin của phòng.'}
          </Alert>
        )}
        <Group justify="flex-end">
          <Button variant="default" onClick={close}>
            Thôi
          </Button>
          <Button
            color="red"
            loading={voidPurchase.isPending}
            disabled={!reason.trim()}
            onClick={confirm}
          >
            Hủy bản ghi
          </Button>
        </Group>
      </Stack>
    </Modal>
  )
}
