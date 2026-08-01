import { Button, Group, Text } from '@mantine/core'
import { IconRefresh } from '@tabler/icons-react'
import { useState } from 'react'

type State = 'idle' | 'checking' | 'up-to-date' | 'has-update' | 'unsupported'

/**
 * Kiểm tra bản cập nhật thủ công.
 *
 * Service worker chỉ tự dò khi mở lại app, nên người dùng đang gặp lỗi và được
 * bảo "cập nhật đi" thì không có cách nào chủ động làm. Nút này lấp chỗ đó.
 *
 * Nếu có bản mới, dải "Có phiên bản mới" của UpdatePrompt sẽ tự hiện lên — nút
 * này chỉ đánh thức việc dò, không tự nạp lại.
 */
export function UpdateSection() {
  const [state, setState] = useState<State>('idle')

  async function check() {
    if (!('serviceWorker' in navigator)) {
      setState('unsupported')
      return
    }
    setState('checking')
    const registration = await navigator.serviceWorker.getRegistration()
    if (!registration) {
      setState('unsupported')
      return
    }
    await registration.update()
    setState(registration.waiting || registration.installing ? 'has-update' : 'up-to-date')
  }

  return (
    <>
      <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="xs">
        Phiên bản
      </Text>
      <Group justify="space-between" wrap="nowrap">
        <Text size="sm" c="dimmed">
          {
            {
              idle: 'Kiểm tra xem có bản mới không.',
              checking: 'Đang kiểm tra…',
              'up-to-date': 'Bạn đang dùng bản mới nhất.',
              'has-update': 'Có bản mới. Chọn “Tải lại” ở dải thông báo bên dưới.',
              unsupported: 'Trình duyệt này không hỗ trợ cập nhật nền.',
            }[state]
          }
        </Text>
        <Button
          variant="default"
          leftSection={<IconRefresh size={16} />}
          loading={state === 'checking'}
          onClick={check}
        >
          Kiểm tra
        </Button>
      </Group>
    </>
  )
}
