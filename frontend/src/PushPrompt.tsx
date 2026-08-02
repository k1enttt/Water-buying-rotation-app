import { Alert, Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useState } from 'react'

import { enablePush, markAsked } from './push'

/**
 * Xin quyền thông báo, hiện SAU khi người dùng ghi nhận lần mua đầu tiên chứ
 * không phải lúc mở app (§11.3) — lúc này họ đã hiểu app dùng để làm gì, và tỷ
 * lệ đồng ý cao hơn hẳn.
 *
 * Từ chối cũng không sao: hộp thư trong app vẫn nhận đủ mọi thông báo.
 */
export function PushPrompt({ opened, onClose }: { opened: boolean; onClose: () => void }) {
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState(false)

  async function allow() {
    setBusy(true)
    setFailed(false)
    try {
      if (await enablePush()) onClose()
      else setFailed(true)
    } finally {
      setBusy(false)
    }
  }

  function later() {
    markAsked()
    onClose()
  }

  return (
    <Modal opened={opened} onClose={later} title="Bật thông báo?" centered>
      <Stack gap="sm">
        <Text size="sm">
          Bật để biết ngay khi tới lượt bạn, hoặc khi có người huých. Không bật thì vẫn xem được ở
          chuông trong app, chỉ là không được báo khi đang đóng app.
        </Text>
        {failed && (
          <Alert color="yellow">
            Chưa bật được. Nếu bạn dùng iPhone, cần thêm app vào Màn hình chính trước thì Safari mới
            cho nhận thông báo.
          </Alert>
        )}
        <Group justify="flex-end">
          <Button variant="outline" onClick={later}>
            Để sau
          </Button>
          <Button loading={busy} onClick={allow}>
            Bật thông báo
          </Button>
        </Group>
      </Stack>
    </Modal>
  )
}
