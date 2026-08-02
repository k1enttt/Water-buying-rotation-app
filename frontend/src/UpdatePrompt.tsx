import { Affix, Button, Group, Paper, Text } from '@mantine/core'
import { useRegisterSW } from 'virtual:pwa-register/react'

import { TAB_BAR_HEIGHT } from './Shell'

/**
 * Hỏi trước khi nạp bản mới, thay vì tự tải lại — người dùng có thể đang mở dở
 * sheet ghi nhận mua, tải lại giữa chừng là mất thao tác.
 */
export function UpdatePrompt() {
  const {
    needRefresh: [needRefresh, setNeedRefresh],
    updateServiceWorker,
  } = useRegisterSW()

  if (!needRefresh) return null

  return (
    // Thanh tab cố định cao TAB_BAR_HEIGHT ở đáy, nên bottom nhỏ hơn số đó đặt
    // dải này nằm bên trong nó và nút "Tải lại" bấm không tới.
    <Affix position={{ bottom: TAB_BAR_HEIGHT + 12, left: 12, right: 12 }}>
      <Paper withBorder shadow="md" p="sm">
        <Group justify="space-between" wrap="nowrap">
          <Text size="sm">Có phiên bản mới.</Text>
          <Group gap="xs" wrap="nowrap">
            <Button variant="outline" size="sm" onClick={() => setNeedRefresh(false)}>
              Để sau
            </Button>
            <Button size="sm" onClick={() => updateServiceWorker(true)}>
              Tải lại
            </Button>
          </Group>
        </Group>
      </Paper>
    </Affix>
  )
}
