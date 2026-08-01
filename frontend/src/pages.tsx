import { Stack, Text, Title } from '@mantine/core'

function Stub({ title, note }: { title: string; note: string }) {
  return (
    <Stack gap="xs">
      <Title order={2}>{title}</Title>
      <Text c="dimmed">{note}</Text>
    </Stack>
  )
}

export const HomePage = () => (
  <Stub
    title="Trang chủ"
    note="Mức nước ba mức, thẻ ai tới lượt, nút Tôi vừa mua nước — đặc tả §10.2 màn 1."
  />
)

export const HistoryPage = () => (
  <Stub title="Lịch sử" note="Timeline nhóm theo tháng, lọc theo người — §10.2 màn 3." />
)

export const MembersPage = () => (
  <Stub title="Thành viên" note="Thanh cân bằng, kéo thả thứ tự vòng — §10.2 màn 4." />
)

export const SettingsPage = () => (
  <Stub title="Cài đặt" note="Mã mời, giờ yên lặng, bắt đầu kỳ mới — §10.2 màn 7." />
)
