import { Button, Group, Text } from '@mantine/core'
import { IconLogout } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'

import { pb, useAuthUser } from './pocketbase'
import { disablePush } from './push'

/**
 * Đăng xuất khỏi tài khoản trên máy này.
 *
 * Không hỏi lại: đăng xuất lùi được, đăng nhập lại là xong — khác hẳn rời phòng
 * ở khối trên. Vì vậy cũng không dùng màu đỏ, để màu đỏ ở màn này chỉ còn nghĩa
 * "không lùi lại được".
 *
 * Hiện luôn email đang đăng nhập: một máy có thể đã đăng nhập bằng tài khoản
 * khác với tài khoản người dùng nghĩ, và nút đăng xuất là chỗ duy nhất trong app
 * họ nhìn thấy điều đó.
 */
export function LogoutSection() {
  const user = useAuthUser()
  const queryClient = useQueryClient()
  const [busy, setBusy] = useState(false)

  async function logout() {
    setBusy(true)
    // Gỡ push TRƯỚC khi xóa phiên, vì route unsubscribe cần token. Bỏ qua lỗi:
    // mất mạng cũng không được chặn đường ra. Xấu nhất là endpoint ở lại tài
    // khoản cũ tới lần đăng nhập sau, chứ không phải kẹt trong app.
    await disablePush().catch(() => {})
    pb.authStore.clear()
    // Dọn cache, nếu không người đăng nhập sau trên cùng máy thấy phòng và lịch
    // sử của người trước nhấp nháy một nhịp trước khi truy vấn mới về.
    queryClient.clear()
    // Không tự navigate: authStore đổi → useAuthUser trả null → RequireAuth đưa
    // về /login. Cùng một đường với hết phiên, không đẻ thêm đường thứ hai.
  }

  return (
    <>
      <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="xs">
        Tài khoản
      </Text>
      <Group justify="space-between" wrap="nowrap">
        <Text size="sm" c="dimmed" truncate>
          {user?.email}
        </Text>
        <Button
          variant="default"
          leftSection={<IconLogout size={18} />}
          loading={busy}
          onClick={logout}
        >
          Đăng xuất
        </Button>
      </Group>
    </>
  )
}
