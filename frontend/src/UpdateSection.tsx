import { Button, Group, Text } from '@mantine/core'
import { IconRefresh } from '@tabler/icons-react'
import { useState } from 'react'

type State =
  | 'idle'
  | 'checking'
  | 'up-to-date'
  | 'has-update'
  | 'failed'
  // Trình duyệt không có Service Worker API.
  | 'unsupported'
  // Có API nhưng chưa đăng ký service worker nào — khác hẳn 'unsupported' và
  // nguyên nhân thường không phải trình duyệt.
  | 'not-registered'

/**
 * Hạn chờ cho một lần dò.
 *
 * try/catch một mình không đủ: server nhận kết nối rồi im (treo, quá tải, đứt
 * giữa chừng) thì update() **không ném lỗi**, nó chờ. Đo thử bằng cách SIGSTOP
 * server: sau 40 giây nút vẫn còn quay. Nên phải tự đặt hạn.
 */
const CHECK_TIMEOUT_MS = 10_000

function rejectAfter(ms: number): Promise<never> {
  return new Promise((_, reject) => setTimeout(() => reject(new Error('quá hạn dò')), ms))
}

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
    try {
      const registration = await navigator.serviceWorker.getRegistration()
      if (!registration) {
        setState('not-registered')
        return
      }
      await Promise.race([registration.update(), rejectAfter(CHECK_TIMEOUT_MS)])
      // Đọc cả `installing`: update() trả về ngay khi tải xong script, lúc đó bản
      // mới mới đang cài chứ chưa kịp sang `waiting` — đo được là 19ms so với
      // 100ms. Chỉ nhìn `waiting` là bỏ sót đúng nhịp người dùng bấm nút.
      setState(registration.waiting || registration.installing ? 'has-update' : 'up-to-date')
    } catch {
      setState('failed')
    }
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
              failed: 'Không hỏi được server. Kiểm tra mạng rồi thử lại.',
              'not-registered': 'Chưa chạy được ở chế độ nền. Tải lại trang rồi thử lại.',
              unsupported: 'Trình duyệt này không hỗ trợ cập nhật nền.',
            }[state]
          }
        </Text>
        <Button
          variant="outline"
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
