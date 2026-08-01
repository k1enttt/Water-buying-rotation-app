import { Alert, Button, Group, Modal, Stack, Text, Textarea } from '@mantine/core'
import { useEffect, useState } from 'react'

import { useNudge } from './queries'

const DEFAULT_NOTE = 'Tới lượt bạn mua nước rồi 💧'

/**
 * Huých một người: gửi thông báo thật vào hộp thư của họ và đẩy push nếu họ đã
 * cho phép. Người huých sửa được câu nhắn trước khi gửi.
 */
export function NudgeModal({
  roomId,
  target,
  onClose,
}: {
  roomId: string
  target: { membershipId: string; displayName: string } | null
  onClose: () => void
}) {
  const [note, setNote] = useState(DEFAULT_NOTE)
  const [sent, setSent] = useState<{ delivered: boolean } | null>(null)
  const nudge = useNudge(roomId)

  useEffect(() => {
    if (target) {
      setNote(DEFAULT_NOTE)
      setSent(null)
      nudge.reset()
    }
    // nudge ổn định giữa các lần render
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [target])

  async function send() {
    if (!target) return
    const result = await nudge.mutateAsync({
      membershipId: target.membershipId,
      note: note.trim(),
    })
    setSent(result)
  }

  return (
    <Modal
      opened={!!target}
      onClose={onClose}
      title={target ? `Huých ${target.displayName}` : ''}
      centered
    >
      <Stack gap="sm">
        {sent ? (
          <>
            <Alert color="green">
              {sent.delivered
                ? `Đã gửi cho ${target?.displayName}.`
                : // Backend hoãn lại khi đang trong giờ yên lặng của người nhận.
                  `${target?.displayName} đang trong giờ yên lặng, thông báo sẽ tới vào sáng mai. Thư đã nằm sẵn trong hộp thư của họ.`}
            </Alert>
            <Button onClick={onClose}>Xong</Button>
          </>
        ) : (
          <>
            <Text size="sm" c="dimmed">
              {target?.displayName} sẽ nhận được thông báo này trong app, và trên điện thoại nếu đã
              bật.
            </Text>
            <Textarea
              label="Nhắn gì?"
              autosize
              minRows={2}
              maxLength={300}
              value={note}
              onChange={(e) => setNote(e.currentTarget.value)}
              data-autofocus
            />
            {nudge.isError && (
              <Alert color="red">
                {(nudge.error as { message?: string })?.message || 'Huých chưa được. Thử lại nhé.'}
              </Alert>
            )}
            <Group justify="flex-end">
              <Button variant="default" onClick={onClose}>
                Thôi
              </Button>
              <Button loading={nudge.isPending} disabled={!note.trim()} onClick={send}>
                Gửi
              </Button>
            </Group>
          </>
        )}
      </Stack>
    </Modal>
  )
}
