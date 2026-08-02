import { Alert, Button, Collapse, Group, Stack, Switch, Text, TextInput } from '@mantine/core'
import { IconBellRinging } from '@tabler/icons-react'
import { useState } from 'react'

import { useAuthUser, type QuietHours } from './pocketbase'
import { enablePush, pushSupported } from './push'
import { useUpdateMe } from './queries'

// E27: khoảng mặc định điền sẵn khi người dùng bật giờ yên lặng lần đầu.
const DEFAULT_QUIET = { from: '22:00', to: '07:00' }

type Permission = NotificationPermission | 'unsupported'

function currentPermission(): Permission {
  return pushSupported() ? Notification.permission : 'unsupported'
}

/**
 * Khối "Thông báo của bạn" ở màn Cài đặt.
 *
 * Tên khối nói rõ "của bạn" là có lý do: cả màn tên là Cài đặt phòng, nhưng hai
 * mục ở đây lưu trên `users` chứ không trên `rooms`. Không nói ra thì admin sẽ
 * tưởng mình đang đặt giờ ngủ cho cả phòng.
 *
 * Lưu ngay khi gạt, không có nút Lưu — đây là cài đặt của riêng người dùng,
 * không ai phải duyệt. Khác với khối Phòng/Luật chơi phía trên vốn chỉ admin sửa.
 */
export function NotificationSection() {
  const user = useAuthUser()
  const save = useUpdateMe()

  // Đọc một lần lúc dựng. KHÔNG đồng bộ lại theo `user` bằng useEffect:
  // pb.authStore.record là getter JSON.parse lại localStorage mỗi lần gọi nên
  // trả về object mới mỗi lần render — cho vào deps là vòng lặp vô hạn.
  const [purchaseAlerts, setPurchaseAlerts] = useState(
    () => user?.notification_prefs?.purchaseRecorded ?? true,
  )
  const [quiet, setQuiet] = useState<QuietHours>(() => ({
    ...DEFAULT_QUIET,
    ...user?.quiet_hours,
    // Chưa cấu hình gì thì backend coi như tắt, nên công tắc phải khởi tạo tắt
    // để không hứa một khoảng yên lặng chưa hề tồn tại.
    enabled: user?.quiet_hours?.enabled ?? false,
  }))

  const [permission, setPermission] = useState<Permission>(currentPermission)
  const [asking, setAsking] = useState(false)

  function togglePurchaseAlerts(on: boolean) {
    setPurchaseAlerts(on)
    save.mutate({ notification_prefs: { purchaseRecorded: on } })
  }

  function updateQuiet(patch: Partial<QuietHours>) {
    const next = { ...quiet, ...patch }
    setQuiet(next)
    // Ô giờ để trống thì backend không đọc ra khoảng nào và im lặng bỏ qua. Giữ
    // ở local, nhập đủ hai đầu rồi mới lưu.
    if (next.from && next.to) save.mutate({ quiet_hours: next })
  }

  async function askPermission() {
    setAsking(true)
    try {
      await enablePush()
    } finally {
      setPermission(currentPermission())
      setAsking(false)
    }
  }

  return (
    <>
      <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="xs">
        Thông báo của bạn
      </Text>

      <Switch
        checked={purchaseAlerts}
        onChange={(e) => togglePurchaseAlerts(e.currentTarget.checked)}
        label="Báo khi người khác mua nước"
        description="Bạn tự ghi thì không báo lại cho chính bạn."
      />

      <Stack gap="xs">
        <Switch
          checked={quiet.enabled}
          onChange={(e) => updateQuiet({ enabled: e.currentTarget.checked })}
          label="Giờ yên lặng"
          description="Thư trong khoảng này được giữ lại, hết giờ mới đẩy. Hộp thư vẫn nhận đủ."
        />
        <Collapse expanded={quiet.enabled}>
          <Group grow>
            <TextInput
              type="time"
              label="Từ"
              value={quiet.from}
              onChange={(e) => updateQuiet({ from: e.currentTarget.value })}
            />
            <TextInput
              type="time"
              label="Đến"
              value={quiet.to}
              onChange={(e) => updateQuiet({ to: e.currentTarget.value })}
            />
          </Group>
        </Collapse>
      </Stack>

      {save.isError && <Alert color="red">Lưu cài đặt chưa được. Thử lại nhé.</Alert>}

      <PushPermission state={permission} busy={asking} onAsk={askPermission} />
    </>
  )
}

/**
 * Trạng thái quyền thông báo của riêng thiết bị này.
 *
 * Có mặt ở đây vì trước đó không có đường nào bật lại: bấm "Để sau" ở PushPrompt
 * là ghi localStorage vĩnh viễn và app không hỏi nữa. Cả bốn nhánh đều nói đúng
 * thứ làm được ở nhánh đó, không nhánh nào vẽ ra nút bấm không chạy.
 */
function PushPermission({
  state,
  busy,
  onAsk,
}: {
  state: Permission
  busy: boolean
  onAsk: () => void
}) {
  if (state === 'granted') {
    return (
      <Text size="xs" c="dimmed">
        Máy này đang nhận được thông báo đẩy.
      </Text>
    )
  }

  if (state === 'default') {
    return (
      <Button
        variant="outline"
        leftSection={<IconBellRinging size={18} />}
        loading={busy}
        onClick={onAsk}
      >
        Bật thông báo trên máy này
      </Button>
    )
  }

  // denied: requestPermission() trả về 'denied' ngay mà không hiện hộp thoại nào,
  // nên vẽ nút "Bật lại" ở đây là vẽ một nút chết. Chỉ còn đường chỉ chỗ.
  if (state === 'denied') {
    return (
      <Alert color="yellow" title="Trình duyệt đang chặn thông báo">
        Bạn đã từ chối trước đó nên app không hỏi lại được nữa. Mở khoá ở biểu tượng bên trái thanh
        địa chỉ → Thông báo → Cho phép. Hai công tắc trên vẫn có tác dụng với hộp thư trong app.
      </Alert>
    )
  }

  return (
    <Alert color="yellow" title="Máy này chưa nhận được thông báo đẩy">
      Nếu bạn dùng iPhone, cần Thêm app vào Màn hình chính thì Safari mới cho nhận thông báo. Hai
      công tắc trên vẫn có tác dụng với hộp thư trong app.
    </Alert>
  )
}
