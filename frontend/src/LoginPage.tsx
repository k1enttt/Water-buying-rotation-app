import { Anchor, Button, Center, Stack, Text, ThemeIcon, Title } from '@mantine/core'
import { IconBrandGoogleFilled, IconDroplet } from '@tabler/icons-react'
import { useEffect, useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router'

import { pb, useAuthUser } from './pocketbase'

export function LoginPage() {
  const user = useAuthUser()
  const navigate = useNavigate()
  const location = useLocation()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  // authWithOAuth2 gọi listAuthMethods() TRƯỚC khi mở popup. Chờ mạng xong thì
  // cú chạm của người dùng đã hết hiệu lực và Safari trên iPhone chặn popup.
  // Nạp sẵn danh sách lúc vào màn để lúc bấm là mở được ngay.
  useEffect(() => {
    pb.collection('users').listAuthMethods().catch(() => {})
  }, [])

  if (user) {
    const from = (location.state as { from?: string } | null)?.from
    return <Navigate to={from ?? '/'} replace />
  }

  async function signIn() {
    setBusy(true)
    setError('')
    try {
      await pb.collection('users').authWithOAuth2({ provider: 'google' })
      const from = (location.state as { from?: string } | null)?.from
      navigate(from ?? '/', { replace: true })
    } catch {
      setError('Đăng nhập chưa xong. Thử lại nhé.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Center h="100dvh" p="xl">
      <Stack align="center" gap={0} w="100%" maw={360}>
        <ThemeIcon size={64} radius="xl" variant="filled">
          <IconDroplet size={32} />
        </ThemeIcon>
        <Title order={1} fz={28} mt="md">
          Tới Lượt
        </Title>
        <Text c="dimmed" size="sm">
          Hết cãi nhau chuyện mua nước
        </Text>

        <Button
          mt={48}
          size="lg"
          fullWidth
          loading={busy}
          onClick={signIn}
          leftSection={<IconBrandGoogleFilled size={20} />}
        >
          Tiếp tục với Google
        </Button>

        {error && (
          <Text c="red" size="sm" mt="sm" ta="center">
            {error}
          </Text>
        )}

        <Text c="dimmed" size="xs" ta="center" mt={48}>
          Tiếp tục là bạn đồng ý với <Anchor size="xs">Điều khoản</Anchor> và{' '}
          <Anchor size="xs">Chính sách riêng tư</Anchor>.
        </Text>
      </Stack>
    </Center>
  )
}
