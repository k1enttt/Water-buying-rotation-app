import { ActionIcon, Badge, Drawer, Indicator, Stack, Text, UnstyledButton } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconBell } from '@tabler/icons-react'

import { formatWhen } from './format'
import type { AppNotification } from './pocketbase'
import { useMarkNotificationRead, useNotifications } from './queries'

/** Chuông trên thanh tiêu đề, kèm số thư chưa đọc. */
export function InboxBell() {
  const [opened, handlers] = useDisclosure(false)
  const { data: notifications } = useNotifications()
  const unread = (notifications ?? []).filter((n) => !n.read_at).length

  return (
    <>
      <Indicator disabled={unread === 0} label={unread} size={16} offset={6}>
        <ActionIcon variant="subtle" onClick={handlers.open} aria-label="Hộp thư">
          <IconBell size={20} />
        </ActionIcon>
      </Indicator>
      <Inbox opened={opened} onClose={handlers.close} items={notifications ?? []} />
    </>
  )
}

function Inbox({
  opened,
  onClose,
  items,
}: {
  opened: boolean
  onClose: () => void
  items: AppNotification[]
}) {
  const markRead = useMarkNotificationRead()

  return (
    <Drawer opened={opened} onClose={onClose} position="right" title="Hộp thư">
      {items.length === 0 ? (
        <Text size="sm" c="dimmed">
          Chưa có thông báo nào.
        </Text>
      ) : (
        <Stack gap="xs">
          {items.map((n) => (
            <UnstyledButton
              key={n.id}
              p="sm"
              onClick={() => !n.read_at && markRead.mutate(n.id)}
              style={{
                borderRadius: 'var(--mantine-radius-sm)',
                border: '1px solid var(--mantine-color-default-border)',
                background: n.read_at ? undefined : 'var(--mantine-primary-color-light)',
              }}
            >
              <Text size="sm" fw={n.read_at ? 500 : 700}>
                {n.title}
              </Text>
              {n.body && (
                <Text size="sm" c="dimmed">
                  {n.body}
                </Text>
              )}
              <Text size="xs" c="dimmed" mt={4}>
                {formatWhen(n.created)}
                {!n.read_at && (
                  <Badge size="xs" ml="xs">
                    mới
                  </Badge>
                )}
              </Text>
            </UnstyledButton>
          ))}
        </Stack>
      )}
    </Drawer>
  )
}
