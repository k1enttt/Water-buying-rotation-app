import { Alert, Button, Group, List, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconLogout } from '@tabler/icons-react'
import { useNavigate } from 'react-router'

import { useLeaveRoom } from './queries'

/**
 * Rời phòng. Đây là thao tác không lùi lại được nên phải hỏi lại một lần nữa,
 * và câu hỏi phải nói rõ chuyện gì xảy ra chứ không chỉ "bạn chắc chứ?".
 */
export function LeaveRoomSection({
  roomId,
  roomName,
  shortfallBottles,
  bottleLabel,
  isLastMember,
}: {
  roomId: string
  roomName: string
  shortfallBottles: number
  bottleLabel: string
  isLastMember: boolean
}) {
  const [opened, handlers] = useDisclosure(false)
  const navigate = useNavigate()
  const leave = useLeaveRoom(roomId)

  async function confirm() {
    await leave.mutateAsync()
    navigate('/', { replace: true })
  }

  return (
    <>
      <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="xs">
        Rời phòng
      </Text>
      <Button
        variant="outline"
        color="red.8"
        leftSection={<IconLogout size={18} />}
        onClick={handlers.open}
      >
        Rời phòng {roomName}
      </Button>

      <Modal opened={opened} onClose={handlers.close} title={`Rời ${roomName}?`} centered>
        <Stack gap="sm">
          <List size="sm" spacing={6}>
            <List.Item>Bạn sẽ không xem được phòng này nữa, trừ khi được mời lại bằng mã.</List.Item>
            <List.Item>Lịch sử mua của bạn ở lại phòng, không ai mất dữ liệu.</List.Item>
            {/* Nói thẳng ra thay vì để họ phát hiện sau. */}
            {shortfallBottles > 0 && (
              <List.Item>
                Bạn đang thiếu <b>{shortfallBottles} {bottleLabel}</b>. Phần thiếu này vẫn ghi trong
                sổ cái sau khi bạn rời.
              </List.Item>
            )}
            {isLastMember && (
              <List.Item>
                Bạn là người cuối cùng, nên phòng sẽ được đóng lại.
              </List.Item>
            )}
          </List>

          {leave.isError && <Alert color="red">Rời phòng chưa được. Thử lại nhé.</Alert>}

          <Group justify="flex-end">
            <Button variant="outline" onClick={handlers.close}>
              Ở lại
            </Button>
            <Button color="red" loading={leave.isPending} onClick={confirm}>
              Rời phòng
            </Button>
          </Group>
        </Stack>
      </Modal>
    </>
  )
}
