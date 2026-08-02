import { Box, Button, CopyButton, Paper, Stack, Text } from '@mantine/core'
import { IconCheck, IconShare } from '@tabler/icons-react'
import QRCode from 'qrcode'
import { useEffect, useRef, useState } from 'react'

/** Cỡ cạnh mã QR. Nhỏ hơn quãng này thì camera điện thoại quét không ra. */
const QR_SIZE = 200

function inviteLinkFor(code: string): string {
  return `${window.location.origin}/j/${code}`
}

function inviteText(roomName: string, code: string): string {
  return `Vào phòng nước "${roomName}" với mình nhé: ${inviteLinkFor(code)} (mã ${code})`
}

/**
 * Ba cách mời một người vào phòng, gom về một chỗ: quét QR, đọc mã, gửi link.
 *
 * Gom lại vì chúng phục vụ ba tình huống khác nhau chứ không phải ba nút giống
 * nhau — link cho người ở xa (đa số), QR cho hai máy đặt cạnh nhau, mã đọc bằng
 * miệng cho lúc cả hai đường trên đều không tiện.
 *
 * Dùng chung giữa bước cuối của luồng tạo phòng và màn Cài đặt. Hai bản sao thì
 * câu mời sẽ trôi khác nhau.
 */
export function InvitePanel({ roomName, code }: { roomName: string; code: string }) {
  return (
    <Stack align="center" gap="sm">
      <QRBox value={inviteLinkFor(code)} />
      <CodeBox code={code} />
      <ShareInviteButton roomName={roomName} code={code} fullWidth />
    </Stack>
  )
}

function QRBox({ value }: { value: string }) {
  const canvas = useRef<HTMLCanvasElement>(null)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    if (!canvas.current) return
    // Nền trắng cứng, không theo chế độ tối: máy quét cần tương phản thật giữa
    // ô đen và nền sáng, QR trắng-trên-đen nhiều máy đọc không ra.
    QRCode.toCanvas(canvas.current, value, {
      width: QR_SIZE,
      margin: 1,
      color: { dark: '#000000', light: '#ffffff' },
    }).catch(() => setFailed(true))
  }, [value])

  if (failed) return null

  return (
    <Paper withBorder p="xs" bg="white">
      <canvas ref={canvas} width={QR_SIZE} height={QR_SIZE} style={{ display: 'block' }} />
    </Paper>
  )
}

function CodeBox({ code }: { code: string }) {
  return (
    <>
      <CopyButton value={code} timeout={2000}>
        {({ copied, copy }) => (
          <Button variant={copied ? 'filled' : 'outline'} size="lg" onClick={copy}>
            <Text ff="monospace" fz={26} fw={700} lts={6}>
              {copied ? 'Đã sao chép' : code}
            </Text>
          </Button>
        )}
      </CopyButton>
      {/* aria-live để trình đọc màn hình cũng biết đã sao chép, không chỉ mắt thấy */}
      <Box aria-live="polite" h={0} style={{ overflow: 'hidden' }}>
        <CopyButton value={code}>{({ copied }) => <>{copied ? 'Đã sao chép' : ''}</>}</CopyButton>
      </Box>
    </>
  )
}

/**
 * Chia sẻ link mời qua khay chia sẻ của hệ điều hành, lui về chép vào clipboard
 * khi không có.
 *
 * Nhánh lui KHÔNG hiếm: navigator.share không tồn tại trên Firefox desktop và
 * trên mọi trang chạy http không phải localhost. Nên nó phải báo là đã chép —
 * bấm một nút mà màn hình không đổi gì thì người dùng tưởng hỏng.
 */
export function ShareInviteButton({
  roomName,
  code,
  fullWidth,
}: {
  roomName: string
  code: string
  fullWidth?: boolean
}) {
  const [copied, setCopied] = useState(false)

  async function share() {
    const text = inviteText(roomName, code)
    if (navigator.share) {
      // Người dùng đóng khay chia sẻ cũng ném lỗi ở đây. Không phải hỏng.
      await navigator.share({ text }).catch(() => {})
      return
    }
    await navigator.clipboard.writeText(text)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <Button
      fullWidth={fullWidth}
      variant={copied ? 'outline' : 'filled'}
      leftSection={copied ? <IconCheck size={18} /> : <IconShare size={18} />}
      onClick={share}
    >
      {copied ? 'Đã chép lời mời' : 'Chia sẻ link mời'}
    </Button>
  )
}
