import { Stack, Text, Title } from '@mantine/core'

// Ba màn của lát sau, để trống có chủ đích cho thanh điều hướng đủ bốn mục.

function Stub({ title, note }: { title: string; note: string }) {
  return (
    <Stack gap="xs">
      <Title order={2}>{title}</Title>
      <Text c="dimmed">{note}</Text>
    </Stack>
  )
}

export const HistoryPage = () => (
  <Stub title="Lịch sử" note="Timeline nhóm theo tháng, lọc theo người — mockup màn 10." />
)

export const MembersPage = () => (
  <Stub title="Thành viên" note="Thanh cân bằng, đổi thứ tự vòng — mockup màn 11." />
)

export const SettingsPage = () => (
  <Stub title="Cài đặt" note="Mã mời, luật chơi, bắt đầu kỳ mới — mockup màn 12." />
)
