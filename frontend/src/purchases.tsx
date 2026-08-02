import { ActionIcon, Alert, Badge, Button, Group, Menu, Modal, Stack, Text, Textarea } from '@mantine/core'
import { useTimeout } from '@mantine/hooks'
import { IconCheck, IconDots, IconQuestionMark, IconTrash } from '@tabler/icons-react'
import { useState } from 'react'

import { formatWhen } from './format'
import type { Purchase } from './pocketbase'
import { useConfirmPurchase, useDisputePurchase, useVoidPurchase } from './queries'

// Một dòng lịch sử mua và luồng hủy đi kèm, dùng chung cho Trang chủ lẫn Lịch sử.
// Ghi nhầm hay được phát hiện ngay sau khi bấm, lúc đó người dùng đang ở Trang
// chủ — bắt họ đổi tab đi tìm lại là đặt rào đúng lúc họ cuống nhất.

/** Thời gian giữ bản ghi vừa hủy trên màn hình để người dùng kịp thấy nó gạch ngang. */
const LINGER_MS = 2000

export function useVoidFlow() {
  const [target, setTarget] = useState<Purchase | null>(null)
  const [justVoided, setJustVoided] = useState<Purchase | null>(null)
  const { start } = useTimeout(() => setJustVoided(null), LINGER_MS)

  return {
    target,
    open: setTarget,
    close: () => setTarget(null),
    justVoided,
    // Hủy xong mà dòng biến mất ngay thì người dùng tin vào mắt chứ không tin
    // vào dòng chữ "bản ghi không bị xóa". Giữ nó lại một nhịp, gạch ngang, rồi
    // mới để nó rơi khỏi bộ lọc.
    onVoided(p: Purchase) {
      setTarget(null)
      setJustVoided(p)
      start()
    },
  }
}

/** mergeJustVoided chèn bản ghi vừa hủy trở lại danh sách, đúng vị trí thời gian. */
export function mergeJustVoided(items: Purchase[], justVoided: Purchase | null): Purchase[] {
  if (!justVoided || items.some((p) => p.id === justVoided.id)) return items
  const out = [...items]
  const at = out.findIndex((p) => p.occurred_at < justVoided.occurred_at)
  out.splice(at === -1 ? out.length : at, 0, justVoided)
  return out
}

export function PurchaseRow({
  purchase,
  bottleLabel,
  roomId,
  isAdmin,
  myMembershipId,
  onVoid,
}: {
  purchase: Purchase
  bottleLabel: string
  roomId: string
  isAdmin: boolean
  myMembershipId: string
  onVoid: () => void
}) {
  const dispute = useDisputePurchase(roomId)
  const confirm = useConfirmPurchase(roomId)
  const voided = purchase.status === 'void'
  const disputed = purchase.status === 'disputed'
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
          {voided && (
            <Badge size="xs" variant="default">
              đã hủy
            </Badge>
          )}
          {purchase.status === 'pending' && (
            <Badge size="xs" variant="outline" color="yellow">
              chờ xác nhận
            </Badge>
          )}
          {disputed && (
            <Badge size="xs" color="red">
              bị phản đối
            </Badge>
          )}
          {names.length > 1 && (
            <Badge size="xs" variant="light">
              mua chung
            </Badge>
          )}
        </Group>
        <Text size="xs" c="dimmed">
          {formatWhen(purchase.occurred_at)}
          {onBehalf && ` · ${author} ghi hộ`}
          {voided && purchase.void_reason && ` · ${purchase.void_reason}`}
          {disputed && ' · đang treo, chờ admin xem'}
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
            {/* Bản ghi đang chờ chính mình trả lời. Thẻ ở Trang chủ chỉ hỏi MỘT
                bản ghi rồi dẫn sang đây; không có mục này thì đường dẫn đó thành
                ngõ cụt — thấy danh sách mà không xác nhận được cái nào. */}
            {purchase.status === 'pending' && purchase.credited_to.includes(myMembershipId) && (
              <Menu.Item
                leftSection={<IconCheck size={14} />}
                disabled={confirm.isPending}
                onClick={() => confirm.mutate(purchase.id)}
              >
                Đúng rồi, tôi đã mua
              </Menu.Item>
            )}
            {/* Gỡ một phản đối là việc phân xử, §7.4 giao cho admin. Không vẽ mục
                này cho người thường: bấm vào chỉ nhận 403. */}
            {disputed && isAdmin && (
              <Menu.Item
                leftSection={<IconCheck size={14} />}
                disabled={confirm.isPending}
                onClick={() => confirm.mutate(purchase.id)}
              >
                Giữ nguyên bản ghi
              </Menu.Item>
            )}
            {!disputed && (
              <Menu.Item
                leftSection={<IconQuestionMark size={14} />}
                disabled={dispute.isPending}
                onClick={() => dispute.mutate(purchase.id)}
              >
                Có gì đó không đúng
              </Menu.Item>
            )}
            <Menu.Item color="red" leftSection={<IconTrash size={14} />} onClick={onVoid}>
              Hủy bản ghi
            </Menu.Item>
          </Menu.Dropdown>
        </Menu>
      )}
    </Group>
  )
}

export function VoidModal({
  roomId,
  purchase,
  onClose,
  onVoided,
}: {
  roomId: string
  purchase: Purchase | null
  onClose: () => void
  onVoided: (p: Purchase) => void
}) {
  const [reason, setReason] = useState('')
  const voidPurchase = useVoidPurchase(roomId)

  async function confirm() {
    if (!purchase) return
    const updated = await voidPurchase.mutateAsync({ id: purchase.id, reason: reason.trim() })
    setReason('')
    voidPurchase.reset()
    onVoided(updated)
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
          <Button variant="outline" onClick={close}>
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
