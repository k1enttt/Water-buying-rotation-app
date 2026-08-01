import { AppShell, Group, Paper, Stack, Text, Title, UnstyledButton } from '@mantine/core'
import {
  IconHistory,
  IconHome,
  IconSettings,
  IconUsers,
  type Icon,
} from '@tabler/icons-react'
import { useEffect } from 'react'
import { NavLink, Navigate, Outlet, useLocation, useParams } from 'react-router'

import { InboxBell } from './Inbox'
import { rememberRoom } from './lastRoom'
import { syncPush } from './push'
import { useRoom } from './queries'

type NavItem = { to: string; label: string; icon: Icon }

// Phòng nằm trong đường dẫn nên mỗi mục điều hướng dựng theo roomId hiện tại.
const NAV_ITEMS = [
  { path: '', label: 'Trang chủ', icon: IconHome },
  { path: 'history', label: 'Lịch sử', icon: IconHistory },
  { path: 'members', label: 'Thành viên', icon: IconUsers },
  { path: 'settings', label: 'Cài đặt', icon: IconSettings },
]

// Cao hơn 44px một chút để vùng chạm đạt chuẩn (§10.3).
export const TAB_BAR_HEIGHT = 56

export function Shell() {
  const { pathname } = useLocation()
  const { roomId = '' } = useParams()
  const { data: room, isError } = useRoom(roomId)

  // Ghi lại phòng đang mở, để lần sau vào "/" biết mở lại đúng phòng này.
  //
  // Chỉ ghi khi phòng đã nạp được: id sai hoặc phòng mình không có quyền vào thì
  // nhớ lại là tự đặt bẫy cho lần mở app sau.
  useEffect(() => {
    if (room?.id) rememberRoom(room.id)
  }, [room?.id])

  // Đối chiếu đăng ký push với quyền hiện có. Đặt ở Shell vì đây là nơi đầu tiên
  // chắc chắn đã đăng nhập — /api/push/subscribe cần token.
  useEffect(() => {
    void syncPush()
  }, [])

  const nav: NavItem[] = NAV_ITEMS.map((item) => ({
    ...item,
    to: item.path ? `/r/${roomId}/${item.path}` : `/r/${roomId}`,
  }))

  // Phòng không tồn tại, hoặc mình không ở trong đó: server trả 404/403.
  // Đừng vẽ ra một phòng rỗng trông y như thật — người dùng sẽ đọc dòng "không
  // ai đang rảnh để mua" và tưởng đó là tình trạng phòng của mình. Đẩy về bộ
  // giải phòng để nó chọn phòng hợp lệ hoặc đưa tới màn bắt đầu, kèm lý do để
  // màn đó nói được vì sao chứ không im lặng.
  if (isError) return <Navigate to="/" replace state={{ noRoomAccess: true }} />

  return (
    <AppShell
      header={{ height: 56 }}
      navbar={{ width: 220, breakpoint: 'sm', collapsed: { mobile: true } }}
      padding="md"
    >
      <AppShell.Header>
        <Group h="100%" px="md" justify="space-between" wrap="nowrap">
          <Title
            order={4}
            style={{ minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
          >
            {room?.name ?? 'Tới Lượt'}
          </Title>
          <InboxBell />
        </Group>
      </AppShell.Header>

      {/* Desktop: điều hướng dọc bên trái. visibleFrom cắt hẳn khỏi cây DOM khi
          thu nhỏ — nếu chỉ để AppShell đẩy ra ngoài màn hình thì trình đọc màn
          hình vẫn đọc thấy, thành ra menu bị đọc hai lần trên điện thoại. */}
      <AppShell.Navbar p="xs" visibleFrom="sm" aria-label="Điều hướng chính">
        <Stack gap={4}>
          {nav.map((item) => (
            <NavButton key={item.to} item={item} active={pathname === item.to} />
          ))}
        </Stack>
      </AppShell.Navbar>

      {/* Chừa chỗ cho thanh tab CỘNG nút nổi neo trên nó, nếu không nội dung
          cuối trang bị nút che mất. */}
      <AppShell.Main pb={{ base: TAB_BAR_HEIGHT + 76, sm: 0 }}>
        <Outlet />
      </AppShell.Main>

      {/* Mobile: thanh dưới cố định. Mantine chưa có sẵn nên dựng bằng Paper
          (§10.1). paddingBottom chừa chỗ cho thanh gesture của iPhone. */}
      <Paper
        component="nav"
        aria-label="Điều hướng chính"
        hiddenFrom="sm"
        withBorder
        radius={0}
        pb="env(safe-area-inset-bottom)"
        pos="fixed"
        bottom={0}
        left={0}
        right={0}
      >
        <Group grow gap={0}>
          {nav.map((item) => (
            <NavButton key={item.to} item={item} active={pathname === item.to} compact />
          ))}
        </Group>
      </Paper>
    </AppShell>
  )
}

function NavButton({
  item,
  active,
  compact,
}: {
  item: NavItem
  active: boolean
  compact?: boolean
}) {
  const color = active ? 'var(--mantine-primary-color-filled)' : 'var(--mantine-color-dimmed)'

  return (
    <UnstyledButton
      component={NavLink}
      to={item.to}
      c={color}
      p="xs"
      h={compact ? TAB_BAR_HEIGHT : undefined}
      style={{ borderRadius: compact ? 0 : 'var(--mantine-radius-sm)' }}
    >
      {compact ? (
        <Stack gap={2} align="center" justify="center" h="100%">
          <item.icon size={20} />
          <Text size="xs">{item.label}</Text>
        </Stack>
      ) : (
        <Group gap="sm">
          <item.icon size={20} />
          <Text size="sm">{item.label}</Text>
        </Group>
      )}
    </UnstyledButton>
  )
}
