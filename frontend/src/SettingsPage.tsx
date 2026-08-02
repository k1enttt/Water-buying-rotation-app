import {
  Alert,
  Button,
  CopyButton,
  Group,
  Modal,
  NumberInput,
  Paper,
  Skeleton,
  Stack,
  Text,
  TextInput,
} from '@mantine/core'
import { IconCheck, IconChevronRight, IconCopy, IconLock, IconUserPlus } from '@tabler/icons-react'
import { useDisclosure, useMediaQuery } from '@mantine/hooks'
import { useEffect, useState } from 'react'
import { useParams } from 'react-router'

import { InvitePanel } from './InvitePanel'
import { TransferAdminModal } from './TransferAdminModal'
import { LeaveRoomSection } from './LeaveRoomSection'
import { LogoutSection } from './LogoutSection'
import { NotificationSection } from './NotificationSection'
import { UpdateSection } from './UpdateSection'
import { useAuthUser } from './pocketbase'
import { useMemberships, useNextBuyer, useRoom, useUpdateRoom } from './queries'

const DEFAULT_EDIT_WINDOW = 15

/**
 * Màn 12, rút gọn có chủ đích.
 *
 * Mockup còn có bắt đầu kỳ mới, tạm dừng phòng, xuất CSV và xóa phòng — backend
 * chưa có gì phía sau bốn mục đó. Vẽ ra công tắc bấm không chạy còn tệ hơn không
 * vẽ: người dùng bật rồi tin là đã bật.
 *
 * Mockup cũng có "Báo khi tới lượt tôi", nhưng không có mã nào sinh thông báo
 * turn_assigned nên mục đó cũng không vẽ.
 *
 * Ở đây chỉ có những thứ backend thật sự đọc.
 */
export function SettingsPage() {
  const { roomId = '' } = useParams()
  const user = useAuthUser()
  const { data: room, isPending } = useRoom(roomId)
  const { data: memberships } = useMemberships(roomId)
  const { data: next } = useNextBuyer(roomId)
  const update = useUpdateRoom(roomId)
  const [inviteOpen, inviteHandlers] = useDisclosure(false)
  const [transferOpen, transferHandlers] = useDisclosure(false)
  // getInitialValueInEffect: false để đọc ngay từ lần render đầu — mặc định của
  // Mantine trả undefined một nhịp, và trên điện thoại nhịp đó là một lần nhấp
  // nháy chữ "Mời" trước khi thu về icon.
  const narrow = useMediaQuery('(max-width: 47.99em)', false, { getInitialValueInEffect: false })

  const [name, setName] = useState('')
  const [bottleLabel, setBottleLabel] = useState('')
  const [editWindow, setEditWindow] = useState<number>(DEFAULT_EDIT_WINDOW)

  useEffect(() => {
    if (!room) return
    setName(room.name)
    setBottleLabel(room.settings?.bottleLabel ?? 'bình 20L')
    setEditWindow(room.settings?.editWindowMinutes ?? DEFAULT_EDIT_WINDOW)
  }, [room])

  if (isPending || !room) return <Skeleton h={240} radius="md" />

  const me = memberships?.find((m) => m.user === user?.id)
  const canEdit = me?.role === 'admin' || room.owner === user?.id

  // Sau route chuyển quyền thì phòng luôn có đúng một trưởng phòng, nhưng dữ
  // liệu cũ có thể còn nhiều — nối tên bằng dấu phẩy thay vì chọn bừa một người.
  const admins = (memberships ?? []).filter((m) => m.role === 'admin')
  const adminNames = admins.map((m) => m.display_name).join(', ') || 'chưa có ai'
  const myStanding = next?.standings.find((s) => s.membershipId === me?.id)

  const dirty =
    name !== room.name ||
    bottleLabel !== (room.settings?.bottleLabel ?? 'bình 20L') ||
    editWindow !== (room.settings?.editWindowMinutes ?? DEFAULT_EDIT_WINDOW)

  return (
    <Stack gap="md">
      <Text size="xs" tt="uppercase" c="dimmed" fw={700}>
        Phòng
      </Text>

      <TextInput
        label="Tên phòng"
        value={name}
        disabled={!canEdit}
        onChange={(e) => setName(e.currentTarget.value)}
      />

      {/* Dòng này là chỗ DUY NHẤT ở màn Cài đặt trả lời "ai là trưởng phòng", và
          cả hai vai đều thấy. Thiếu nó thì thành viên bị chặn ở dưới đọc xong
          dòng "chỉ trưởng phòng đổi được" là hết đường — không biết nhắn ai. */}
      <div>
        <Text size="sm" fw={500} mb={4}>
          Trưởng phòng
        </Text>
        {canEdit ? (
          <Button
            variant="outline"
            fullWidth
            justify="space-between"
            rightSection={<IconChevronRight size={16} />}
            onClick={transferHandlers.open}
          >
            {adminNames} (bạn)
          </Button>
        ) : (
          <Paper withBorder p="sm">
            <Text size="sm" fw={600}>
              {adminNames}
            </Text>
          </Paper>
        )}
      </div>

      <TransferAdminModal
        opened={transferOpen}
        onClose={transferHandlers.close}
        roomId={roomId}
        memberships={memberships ?? []}
        myMembershipId={me?.id ?? ''}
      />

      <div>
        <Text size="sm" fw={500} mb={4}>
          Mã mời
        </Text>
        {/* Nút mời nằm NGOÀI ô mã: ô mã tự nó đã là một <button> sao chép, lồng
            nút trong nút là HTML không hợp lệ và chạm vào chỗ giao nhau thì
            không đoán được cái nào ăn. */}
        <Group gap="xs" wrap="nowrap" align="stretch">
          <CopyButton value={room.code} timeout={2000}>
            {({ copied, copy }) => (
              <Paper
                component="button"
                type="button"
                withBorder
                p="sm"
                flex={1}
                onClick={copy}
                style={{ cursor: 'pointer', textAlign: 'left' }}
              >
                <Group justify="space-between">
                  <Text ff="monospace" fz="xl" fw={700} lts={4}>
                    {room.code}
                  </Text>
                  {copied ? <IconCheck size={18} /> : <IconCopy size={18} />}
                </Group>
              </Paper>
            )}
          </CopyButton>
          {/* h="auto" để bỏ chiều cao cố định của Button, nhường cho align="stretch"
              của Group kéo nó cao bằng ô mã. Trên màn hẹp bỏ chữ, giữ lại nhãn cho
              trình đọc màn hình — icon một mình không nói được gì. */}
          <Button
            variant="outline"
            h="auto"
            px={narrow ? 'md' : undefined}
            aria-label="Mời người vào phòng"
            leftSection={narrow ? undefined : <IconUserPlus size={18} />}
            onClick={inviteHandlers.open}
          >
            {narrow ? <IconUserPlus size={20} /> : 'Mời'}
          </Button>
        </Group>
        <Text size="xs" c="dimmed" mt={4}>
          {/* Không nhắc tên nút: trên màn hẹp nút chỉ còn icon, chữ "Mời" biến mất. */}
          Chạm mã để sao chép, hoặc dùng nút bên cạnh để quét QR và gửi link.
        </Text>
      </div>

      <Modal opened={inviteOpen} onClose={inviteHandlers.close} title={`Mời vào ${room.name}`} centered>
        <InvitePanel roomName={room.name} code={room.code} />
      </Modal>

      <TextInput
        label="Gọi thứ phải mua là gì"
        description="Nhãn này xuất hiện khắp app."
        value={bottleLabel}
        disabled={!canEdit}
        onChange={(e) => setBottleLabel(e.currentTarget.value)}
      />

      <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="xs">
        Luật chơi
      </Text>

      <NumberInput
        label="Sửa hoặc hủy được trong bao lâu"
        description="Tính từ lúc ghi nhận. Quá hạn thì cần admin của phòng."
        suffix=" phút"
        min={1}
        max={1440}
        value={editWindow}
        disabled={!canEdit}
        onChange={(v) => setEditWindow(typeof v === 'number' ? v : DEFAULT_EDIT_WINDOW)}
      />

      {/* Nói đích danh ai mở được, thay vì chỉ nói "bạn không được". Câu cũ là
          một ngõ cụt; câu này biến nó thành bước tiếp theo. */}
      {!canEdit && (
        <Alert variant="light" icon={<IconLock size={18} />}>
          Chỉ trưởng phòng đổi được. Nhắn <b>{adminNames}</b> nếu cả phòng muốn đổi.
        </Alert>
      )}
      {update.isError && <Alert color="red">Lưu chưa được. Thử lại nhé.</Alert>}

      {canEdit && (
        <Button
          disabled={!dirty}
          loading={update.isPending}
          onClick={() =>
            update.mutate({
              name: name.trim() || room.name,
              settings: { ...room.settings, bottleLabel: bottleLabel.trim(), editWindowMinutes: editWindow },
            })
          }
        >
          Lưu
        </Button>
      )}

      <NotificationSection />

      <UpdateSection />

      <LeaveRoomSection
        roomId={roomId}
        roomName={room.name}
        // Dùng giá trị đã lưu chứ không phải ô đang sửa dở.
        bottleLabel={room.settings?.bottleLabel ?? 'bình'}
        shortfallBottles={myStanding?.shortfallBottles ?? 0}
        isLastMember={(next?.standings.length ?? 0) <= 1}
      />

      <Text size="xs" c="dimmed" mt="lg">
        Bắt đầu kỳ mới và xuất CSV sẽ xuất hiện ở đây khi phần backend tương ứng được làm.
      </Text>

      <LogoutSection />
    </Stack>
  )
}
