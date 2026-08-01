import { AppShell, Group, Paper, Stack, Text, Title, UnstyledButton } from '@mantine/core'
import {
  IconHistory,
  IconHome,
  IconSettings,
  IconUsers,
  type Icon,
} from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { NavLink, useLocation } from 'react-router'

type NavItem = { to: string; label: string; icon: Icon }

const NAV: NavItem[] = [
  { to: '/', label: 'Trang chủ', icon: IconHome },
  { to: '/lich-su', label: 'Lịch sử', icon: IconHistory },
  { to: '/thanh-vien', label: 'Thành viên', icon: IconUsers },
  { to: '/cai-dat', label: 'Cài đặt', icon: IconSettings },
]

// Cao hơn 44px một chút để vùng chạm đạt chuẩn (§10.3).
const TOUCH_TARGET = 56

export function Shell({ children }: { children: ReactNode }) {
  const { pathname } = useLocation()

  return (
    <AppShell
      header={{ height: 56 }}
      navbar={{ width: 220, breakpoint: 'sm', collapsed: { mobile: true } }}
      padding="md"
    >
      <AppShell.Header>
        <Group h="100%" px="md">
          <Title order={4}>Tới Lượt</Title>
        </Group>
      </AppShell.Header>

      {/* Desktop: điều hướng dọc bên trái. visibleFrom cắt hẳn khỏi cây DOM khi
          thu nhỏ — nếu chỉ để AppShell đẩy ra ngoài màn hình thì trình đọc màn
          hình vẫn đọc thấy, thành ra menu bị đọc hai lần trên điện thoại. */}
      <AppShell.Navbar p="xs" visibleFrom="sm" aria-label="Điều hướng chính">
        <Stack gap={4}>
          {NAV.map((item) => (
            <NavButton key={item.to} item={item} active={pathname === item.to} />
          ))}
        </Stack>
      </AppShell.Navbar>

      <AppShell.Main pb={{ base: TOUCH_TARGET + 16, sm: 0 }}>{children}</AppShell.Main>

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
          {NAV.map((item) => (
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
      h={compact ? TOUCH_TARGET : undefined}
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
