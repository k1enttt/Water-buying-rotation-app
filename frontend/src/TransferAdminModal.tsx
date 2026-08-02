import { Alert, Button, Modal, Radio, Stack, Text } from '@mantine/core'
import { useState } from 'react'

import type { Membership } from './pocketbase'
import { useTransferAdmin } from './queries'

/**
 * Trao quyền trưởng phòng cho người khác (mockup 12a).
 *
 * Hậu quả nằm trên chính cái nút: bấm xong là mất quyền, và không tự lấy lại
 * được vì lúc đó đã là thành viên thường.
 */
export function TransferAdminModal({
  opened,
  onClose,
  roomId,
  memberships,
  myMembershipId,
}: {
  opened: boolean
  onClose: () => void
  roomId: string
  memberships: Membership[]
  myMembershipId: string
}) {
  const [picked, setPicked] = useState<string | null>(null)
  const transfer = useTransferAdmin(roomId)

  // Thành viên ảo không đăng nhập được nên không giữ quyền được. Backend cũng
  // chặn; đây chỉ là không bày ra lựa chọn sẽ bị từ chối.
  const candidates = memberships.filter(
    (m) => m.id !== myMembershipId && m.status !== 'left' && m.user,
  )
  const target = candidates.find((m) => m.id === picked)

  function close() {
    setPicked(null)
    transfer.reset()
    onClose()
  }

  return (
    <Modal opened={opened} onClose={close} title="Chuyển quyền trưởng phòng" centered>
      {candidates.length === 0 ? (
        <Stack gap="sm">
          <Text size="sm">
            Chưa có ai nhận quyền được. Phòng cần thêm ít nhất một người đã đăng nhập bằng tài
            khoản của họ.
          </Text>
          <Button variant="outline" onClick={close}>
            Đóng
          </Button>
        </Stack>
      ) : (
        <Stack gap="sm">
          <Radio.Group value={picked} onChange={setPicked} label="Giao cho ai?">
            <Stack gap="xs" mt="xs">
              {candidates.map((m) => (
                <Radio key={m.id} value={m.id} label={m.display_name} />
              ))}
            </Stack>
          </Radio.Group>

          {transfer.isError && <Alert color="red">Chuyển chưa được. Thử lại nhé.</Alert>}

          <Button
            disabled={!target}
            loading={transfer.isPending}
            onClick={() => target && transfer.mutateAsync(target.id).then(close)}
          >
            {target
              ? `${target.display_name} sẽ thành trưởng phòng`
              : 'Chọn một người ở trên'}
          </Button>
          <Text size="xs" c="dimmed">
            Bạn mất quyền sửa luật chơi và đổi thứ tự vòng ngay sau khi chuyển.
          </Text>
        </Stack>
      )}
    </Modal>
  )
}
