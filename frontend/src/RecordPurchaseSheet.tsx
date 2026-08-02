import {
  ActionIcon,
  Alert,
  Avatar,
  Button,
  Chip,
  Collapse,
  Drawer,
  Group,
  Modal,
  Stack,
  Text,
  TextInput,
  Textarea,
} from '@mantine/core'
import { useCounter, useDisclosure, useMediaQuery } from '@mantine/hooks'
import { IconMinus, IconPlus } from '@tabler/icons-react'
import { useEffect, useState } from 'react'

import { type Membership } from './pocketbase'
import { useRecordPurchase } from './queries'

type Props = {
  opened: boolean
  onClose: () => void
  roomId: string
  bottleLabel: string
  memberships: Membership[]
  myMembershipId: string
  onRecorded?: () => void
}

export function RecordPurchaseSheet(props: Props) {
  const isDesktop = useMediaQuery('(min-width: 48em)')
  const body = <SheetBody {...props} />

  // Cùng một nội dung, chỉ khác vỏ: kéo lên từ dưới trên điện thoại, hộp thoại
  // trên desktop.
  return isDesktop ? (
    <Modal opened={props.opened} onClose={props.onClose} title="Ghi nhận mua nước" centered>
      {body}
    </Modal>
  ) : (
    <Drawer
      opened={props.opened}
      onClose={props.onClose}
      position="bottom"
      title="Ghi nhận mua nước"
      size="auto"
    >
      {body}
    </Drawer>
  )
}

function SheetBody({
  opened,
  onClose,
  roomId,
  bottleLabel,
  memberships,
  myMembershipId,
  onRecorded,
}: Props) {
  const [credited, setCredited] = useState<string[]>([])
  const [quantity, quantityHandlers] = useCounter(1, { min: 1, max: 20 })
  const [showMore, moreHandlers] = useDisclosure(false)
  const [occurredAt, setOccurredAt] = useState('')
  const [note, setNote] = useState('')
  const record = useRecordPurchase(roomId)

  // Mở lại sheet là về mặc định: tính cho mình, một bình, bây giờ.
  useEffect(() => {
    if (opened) {
      setCredited(myMembershipId ? [myMembershipId] : [])
      quantityHandlers.set(1)
      moreHandlers.close()
      setOccurredAt('')
      setNote('')
    }
    // quantityHandlers và moreHandlers ổn định giữa các lần render
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [opened, myMembershipId])

  const forOthers = credited.length > 0 && !credited.includes(myMembershipId)
  const creditedNames = memberships
    .filter((m) => credited.includes(m.id))
    .map((m) => m.display_name)
    .join(' và ')

  async function submit() {
    await record.mutateAsync({
      credited_to: credited,
      quantity,
      occurred_at: occurredAt ? new Date(occurredAt).toISOString() : new Date().toISOString(),
      note: note.trim() || undefined,
    })
    onClose()
    onRecorded?.()
  }

  return (
    <Stack gap="md">
      <div>
        <Text size="xs" tt="uppercase" c="dimmed" fw={700} mb="xs">
          Ai được tính lượt?
        </Text>
        {/* Chọn nhiều người = mua chung, lượt chia đều. Chip.Group cho sẵn ngữ
            nghĩa lựa chọn và điều khiển bằng bàn phím, khác với Avatar trần. */}
        <Chip.Group multiple value={credited} onChange={setCredited}>
          <Group gap="xs">
            {memberships.map((m) => (
              <Chip key={m.id} value={m.id} size="sm">
                <Group gap={6} wrap="nowrap">
                  <Avatar name={m.display_name} color="initials" size={18} />
                  {m.id === myMembershipId ? 'Bạn' : m.display_name}
                </Group>
              </Chip>
            ))}
          </Group>
        </Chip.Group>
      </div>

      {/* Nhìn avatar được chọn thôi thì không rõ là "Bình mua" hay "tôi mua cho
          Bình" — một câu là đủ, không cần ba lựa chọn radio. */}
      {forOthers && (
        <Alert variant="light" p="xs">
          <Text size="xs">
            Coi như <b>{creditedNames}</b> đã mua lượt này. {creditedNames} sẽ được hỏi xác nhận —
            lượt tính ngay, không phải chờ.
          </Text>
        </Alert>
      )}

      <Group justify="space-between">
        <Text size="xs" tt="uppercase" c="dimmed" fw={700}>
          Số {bottleLabel}
        </Text>
        <Group gap="xs">
          <ActionIcon variant="default" onClick={quantityHandlers.decrement} aria-label="Bớt một">
            <IconMinus size={16} />
          </ActionIcon>
          <Text fw={700} w={24} ta="center">
            {quantity}
          </Text>
          <ActionIcon variant="default" onClick={quantityHandlers.increment} aria-label="Thêm một">
            <IconPlus size={16} />
          </ActionIcon>
        </Group>
      </Group>

      <Button variant="outline" size="compact-sm" onClick={moreHandlers.toggle}>
        Tùy chọn khác · lùi ngày, ghi chú
      </Button>
      <Collapse expanded={showMore}>
        <Stack gap="sm">
          {/* type="datetime-local" gọi thẳng bộ chọn của hệ điều hành — trên điện
              thoại dễ dùng hơn mọi bộ chọn viết bằng JS, và không tốn thư viện. */}
          <TextInput
            type="datetime-local"
            label="Thời điểm mua"
            description="Để trống là bây giờ"
            value={occurredAt}
            onChange={(e) => setOccurredAt(e.currentTarget.value)}
          />
          <Textarea
            label="Ghi chú"
            autosize
            minRows={2}
            value={note}
            onChange={(e) => setNote(e.currentTarget.value)}
          />
        </Stack>
      </Collapse>

      {record.isError && <Alert color="red">Ghi nhận chưa được. Thử lại nhé.</Alert>}

      <Button
        size="md"
        loading={record.isPending}
        disabled={credited.length === 0}
        onClick={submit}
      >
        Xong
      </Button>
    </Stack>
  )
}
