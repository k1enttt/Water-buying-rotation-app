import {
  ActionIcon,
  Alert,
  Avatar,
  Badge,
  Button,
  Card,
  Center,
  Container,
  Divider,
  Group,
  List,
  Loader,
  PinInput,
  Radio,
  Stack,
  Stepper,
  Text,
  TextInput,
} from '@mantine/core'
import { useListState } from '@mantine/hooks'
import {
  IconArrowLeft,
  IconCheck,
  IconChevronDown,
  IconChevronUp,
  IconLock,
  IconX,
} from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Navigate, useLocation, useNavigate, useParams } from 'react-router'

import { InvitePanel } from './InvitePanel'
import { pb, useAuthUser, type InvitePreview } from './pocketbase'
import {
  keys,
  useClaimMembership,
  useCreateRoom,
  useInvite,
  useNextBuyer,
  useRooms,
} from './queries'

const ROOM_CODE_LENGTH = 6

function Screen({ title, onBack, children }: { title?: string; onBack?: () => void; children: React.ReactNode }) {
  return (
    <Container size={420} px="md" py="md">
      {(title || onBack) && (
        <Group gap="xs" mb="md">
          {onBack && (
            <ActionIcon variant="subtle" onClick={onBack} aria-label="Quay lại">
              <IconArrowLeft size={18} />
            </ActionIcon>
          )}
          <Text fw={600}>{title}</Text>
        </Group>
      )}
      {children}
    </Container>
  )
}

// --- 02 · Bắt đầu ------------------------------------------------------------

export function StartPage() {
  const user = useAuthUser()
  const navigate = useNavigate()
  const location = useLocation()
  const qc = useQueryClient()
  const [code, setCode] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  // Bị đá về đây từ một link phòng mà mình không có quyền vào — thường là ai đó
  // dán link phòng vào nhóm chat. Nói ra lý do, nếu không họ tưởng link hỏng.
  //
  // Đọc một lần rồi xoá: state của react-router nằm trong history entry nên
  // sống sót qua cả reload, không xoá thì cảnh báo dính lại mãi ở màn này.
  const [noRoomAccess] = useState(
    () => !!(location.state as { noRoomAccess?: boolean } | null)?.noRoomAccess,
  )
  useEffect(() => {
    if (noRoomAccess) navigate(location.pathname, { replace: true, state: null })
    // chỉ chạy một lần sau lần render đầu
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // Mã sai phải báo ngay tại chỗ chứ không chuyển màn rồi mới báo, nên kiểm tra
  // trước khi điều hướng. fetchQuery vừa kiểm vừa nạp sẵn cache cho màn sau.
  async function join(value: string) {
    setBusy(true)
    setError('')
    try {
      await qc.fetchQuery({
        queryKey: keys.invite(value),
        queryFn: () => pb.send<InvitePreview>(`/api/invites/${value}`, {}),
      })
      navigate(`/j/${value}`)
    } catch {
      setError('Không tìm thấy phòng nào với mã này')
    } finally {
      setBusy(false)
    }
  }

  // Người đã có phòng vẫn vào được màn này — mockup định dùng lại nó cho "vào
  // phòng khác". Nhưng không có thanh tab ở đây, nên thiếu nút quay lại là ngõ
  // cụt: vào rồi không có đường nào về phòng của mình.
  const { data: rooms } = useRooms()
  const hasRooms = !!rooms?.length

  return (
    <Screen
      title={hasRooms ? 'Vào phòng khác' : undefined}
      onBack={hasRooms ? () => navigate('/') : undefined}
    >
      <Text ta="center" fw={700} fz="lg" mb="lg">
        Chào {user?.name || 'bạn'} 👋
      </Text>

      {noRoomAccess && (
        <Alert color="yellow" mb="md">
          Bạn chưa ở trong phòng đó. Nhập mã mời bên dưới để tham gia, hoặc nhờ người trong phòng
          gửi lại link mời.
        </Alert>
      )}

      <Card withBorder padding="md" style={{ borderColor: 'var(--mantine-primary-color-filled)' }}>
        <Text size="xs" tt="uppercase" fw={700} c="var(--mantine-primary-color-filled)" mb="sm">
          Được rủ vào phòng?
        </Text>
        <Center>
          <PinInput
            length={ROOM_CODE_LENGTH}
            value={code}
            error={!!error}
            oneTimeCode
            type={/^[a-zA-Z0-9]$/}
            onChange={(v) => {
              setCode(v.toUpperCase())
              setError('')
            }}
            onComplete={(v) => join(v.toUpperCase())}
          />
        </Center>
        {error && (
          <Text c="red" size="sm" mt="xs" ta="center">
            {error}
          </Text>
        )}
        <Button
          fullWidth
          mt="md"
          loading={busy}
          disabled={code.length < ROOM_CODE_LENGTH}
          onClick={() => join(code)}
        >
          Tham gia phòng
        </Button>
      </Card>

      {/* Mỗi người chỉ giữ một phòng, nên đã có phòng thì không mời tạo thêm —
          màn này lúc đó chỉ còn việc vào phòng khác bằng mã. */}
      {!hasRooms && (
        <>
          <Divider label="hoặc" my="lg" />
          <Card withBorder padding="md">
            <Text fw={600}>Bạn là người đầu tiên?</Text>
            <Text size="sm" c="dimmed" mb="sm">
              Không cần ai cài app trước.
            </Text>
            <Button variant="outline" fullWidth onClick={() => navigate('/create')}>
              + Tạo phòng mới
            </Button>
          </Card>
        </>
      )}
    </Screen>
  )
}

// --- 03/04/05 · Tạo phòng ----------------------------------------------------

const NAME_SUGGESTIONS = ['Phòng trọ', 'KTX', 'Nhà 12A', 'Lab']

type DraftMember = { key: string; name: string; isMe: boolean }

export function CreateRoomPage() {
  const user = useAuthUser()
  const navigate = useNavigate()
  const createRoom = useCreateRoom()
  const { data: rooms, isPending: roomsPending } = useRooms()

  const [step, setStep] = useState(0)
  const [name, setName] = useState('')
  const [unitLabel, setUnitLabel] = useState('bình 20L')
  const [created, setCreated] = useState<{ id: string; code: string } | null>(null)

  const [members, handlers] = useListState<DraftMember>([
    { key: crypto.randomUUID(), name: user?.name || 'Tôi', isMe: true },
  ])
  const [draft, setDraft] = useState('')
  const [memberError, setMemberError] = useState('')

  function commitDraft() {
    const value = draft.trim()
    if (!value) return
    if (members.some((m) => m.name.toLowerCase() === value.toLowerCase())) {
      setMemberError('Tên này đã có trong danh sách')
      return
    }
    handlers.append({ key: crypto.randomUUID(), name: value, isMe: false })
    setDraft('')
    setMemberError('')
  }

  async function submit() {
    const room = await createRoom.mutateAsync({
      name: name.trim(),
      unitLabel: unitLabel.trim(),
      memberNames: members.map((m) => m.name),
    })
    setCreated({ id: room.id, code: room.code })
    setStep(2)
  }

  if (roomsPending) {
    return (
      <Center h="100dvh">
        <Loader />
      </Center>
    )
  }
  // Mỗi người chỉ giữ một phòng. Điều kiện `!created` là bắt buộc: tạo xong thì
  // danh sách phòng được nạp lại và rooms.length thành 1, không chừa chỗ này ra
  // thì người dùng bị đá đi ngay trước khi kịp copy mã mời ở bước 3.
  if (rooms?.length && !created) return <Navigate to="/" replace />

  return (
    <Screen title="Tạo phòng" onBack={step === 0 ? () => navigate('/start') : () => setStep(step - 1)}>
      <Stepper active={step} size="sm" mb="lg" allowNextStepsSelect={false}>
        <Stepper.Step label="Tên phòng" />
        <Stepper.Step label="Thành viên" />
        <Stepper.Step label="Mời" />
      </Stepper>

      {step === 0 && (
        <Stack>
          <TextInput
            label="Gọi phòng này là gì?"
            placeholder="305 B3"
            value={name}
            onChange={(e) => setName(e.currentTarget.value)}
            data-autofocus
          />
          <Group gap="xs">
            {NAME_SUGGESTIONS.map((s) => (
              <Button key={s} variant="outline" size="compact-sm" onClick={() => setName(s)}>
                {s}
              </Button>
            ))}
          </Group>
          <TextInput
            label="Gọi thứ phải mua là gì?"
            description="Nhãn này xuất hiện khắp app nên hỏi sớm, hỏi một lần."
            value={unitLabel}
            onChange={(e) => setUnitLabel(e.currentTarget.value)}
          />
          <Button mt="md" disabled={!name.trim()} onClick={() => setStep(1)}>
            Tiếp tục
          </Button>
        </Stack>
      )}

      {step === 1 && (
        <Stack>
          <div>
            <Text fw={600}>Ai ở trong phòng?</Text>
            <Text size="sm" c="dimmed">
              Chỉ cần tên — họ chưa cần cài app.
            </Text>
          </div>

          <Card withBorder padding={0}>
            {members.map((m, i) => (
              <Group key={m.key} px="sm" py={6} gap="sm" wrap="nowrap">
                <Text size="xs" c="dimmed" w={14} ta="center">
                  {i + 1}
                </Text>
                <Avatar name={m.name} color="initials" size="sm" />
                <Text size="sm" fw={600} style={{ flex: 1 }}>
                  {m.name}
                </Text>
                {m.isMe && <Badge size="xs">bạn</Badge>}
                <ActionIcon
                  variant="subtle"
                  size="sm"
                  disabled={i === 0}
                  onClick={() => handlers.reorder({ from: i, to: i - 1 })}
                  aria-label={`Đưa ${m.name} lên trên`}
                >
                  <IconChevronUp size={14} />
                </ActionIcon>
                <ActionIcon
                  variant="subtle"
                  size="sm"
                  disabled={i === members.length - 1}
                  onClick={() => handlers.reorder({ from: i, to: i + 1 })}
                  aria-label={`Đưa ${m.name} xuống dưới`}
                >
                  <IconChevronDown size={14} />
                </ActionIcon>
                {!m.isMe && (
                  <ActionIcon
                    variant="subtle"
                    size="sm"
                    c="dimmed"
                    onClick={() => handlers.remove(i)}
                    aria-label={`Xoá ${m.name}`}
                  >
                    <IconX size={14} />
                  </ActionIcon>
                )}
              </Group>
            ))}

            {/* Ô nhập là phần tử ANH EM của danh sách, không nằm trong map — nếu
                nó là một mục của mảng thì mỗi lần thêm tên nó sẽ bị dựng lại và
                mất con trỏ, gõ liền mấy tên không nổi. */}
            <Group px="sm" py={6} gap="sm" wrap="nowrap" bg="var(--mantine-color-default-hover)">
              <Text size="xs" c="dimmed" w={14} ta="center">
                {members.length + 1}
              </Text>
              <TextInput
                variant="unstyled"
                placeholder="Thêm tên…"
                value={draft}
                error={memberError || undefined}
                style={{ flex: 1 }}
                onChange={(e) => {
                  setDraft(e.currentTarget.value)
                  setMemberError('')
                }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault()
                    commitDraft()
                  }
                }}
              />
              <ActionIcon variant="subtle" onClick={commitDraft} aria-label="Thêm tên">
                <IconCheck size={16} />
              </ActionIcon>
            </Group>
          </Card>

          <Text size="xs" c="dimmed">
            Người số 1 mua {unitLabel || 'bình'} đầu tiên. Dùng mũi tên để đổi thứ tự.
          </Text>

          {createRoom.isError && <Alert color="red">Tạo phòng chưa được. Thử lại nhé.</Alert>}

          <Button mt="md" loading={createRoom.isPending} onClick={submit}>
            Tiếp tục
          </Button>
        </Stack>
      )}

      {step === 2 && created && (
        <Stack align="center">
          <Text fw={700} fz="lg" ta="center">
            Phòng {name} đã sẵn sàng 🎉
          </Text>

          <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="md" ta="center">
            Cho người cùng phòng quét, hoặc gửi link
          </Text>
          <InvitePanel roomName={name} code={created.code} />

          <Button variant="outline" fullWidth onClick={() => navigate(`/r/${created.id}`)}>
            Để sau
          </Button>
        </Stack>
      )}
    </Screen>
  )
}

/**
 * Cửa chặn trước màn nhận tên, khi người mở lời mời đang ở một phòng khác.
 *
 * Đây là màn hình duy nhất trong app nói cho người dùng biết họ sắp mất quyền
 * xem một phòng. Nên nó liệt kê đúng những gì xảy ra, kể cả phần khó nghe — số
 * bình còn thiếu ở phòng cũ — thay vì để họ phát hiện sau khi đã bấm.
 */
function SwitchRoomGate({
  invite,
  currentRoom,
  onAccept,
  onDecline,
}: {
  invite: InvitePreview
  currentRoom: { id: string; name: string }
  onAccept: () => void
  onDecline: () => void
}) {
  const { data: next } = useNextBuyer(currentRoom.id)
  const me = next?.standings.find((s) => s.isYou)
  const shortfall = me?.shortfallBottles ?? 0

  return (
    <Screen title="Bạn đã có phòng rồi">
      <Card withBorder padding="md" ta="center" mb="md">
        <Text fw={600}>Bạn được {invite.invitedBy || 'bạn cùng phòng'} mời</Text>
        <Text size="sm" c="dimmed">
          vào phòng <b>{invite.roomName}</b>
        </Text>
      </Card>

      <Text size="sm">
        Bạn đang ở phòng <b>{currentRoom.name}</b>. Mỗi người chỉ giữ một phòng, nên vào{' '}
        <b>{invite.roomName}</b> nghĩa là rời <b>{currentRoom.name}</b>.
      </Text>

      <Text size="xs" tt="uppercase" c="dimmed" fw={700} mt="md" mb="xs">
        Rời {currentRoom.name} thì
      </Text>
      <List size="sm" spacing={6}>
        <List.Item>Bạn không xem được phòng đó nữa, trừ khi được mời lại bằng mã.</List.Item>
        <List.Item>Lịch sử mua của bạn ở lại phòng, không ai mất dữ liệu.</List.Item>
        {shortfall > 0 && (
          <List.Item>
            Bạn đang thiếu <b>{shortfall} bình</b>. Phần thiếu vẫn ghi trong sổ cái sau khi bạn rời.
          </List.Item>
        )}
      </List>

      <Button fullWidth mt="lg" onClick={onAccept}>
        Chuyển sang {invite.roomName}
      </Button>
      <Button variant="outline" fullWidth mt="xs" onClick={onDecline}>
        Từ chối, ở lại {currentRoom.name}
      </Button>
    </Screen>
  )
}

// --- 06 · Nhận tên -----------------------------------------------------------

export function ClaimPage() {
  const { code = '' } = useParams()
  const navigate = useNavigate()
  const { data, isPending, isError } = useInvite(code)
  const claim = useClaimMembership(code)
  const [picked, setPicked] = useState<string>('')
  const [newName, setNewName] = useState('')
  // Đã hiểu và chấp nhận đổi phòng. Chưa bấm thì màn chọn tên không hiện ra.
  const [switching, setSwitching] = useState(false)

  if (isPending) {
    return (
      <Center h="100dvh">
        <Loader />
      </Center>
    )
  }
  if (isError || !data) {
    return (
      <Screen title="Vào phòng" onBack={() => navigate('/start')}>
        <Alert color="red">Không tìm thấy phòng nào với mã này.</Alert>
      </Screen>
    )
  }

  // Đã ở trong phòng rồi thì khỏi hỏi lại.
  if (data.alreadyIn) {
    navigate(`/r/${data.roomId}`, { replace: true })
    return null
  }

  // Mỗi người chỉ giữ một phòng: đang ở phòng khác thì phải hỏi lại trước, chứ
  // không để họ chọn tên xong mới báo là sắp mất phòng cũ.
  if (data.currentRoom && !switching) {
    return (
      <SwitchRoomGate
        invite={data}
        currentRoom={data.currentRoom}
        onAccept={() => setSwitching(true)}
        onDecline={() => navigate(`/r/${data.currentRoom!.id}`, { replace: true })}
      />
    )
  }

  const isNew = picked === 'new'

  async function confirm() {
    const result = await claim.mutateAsync({
      ...(isNew ? { displayName: newName.trim() } : { membershipId: picked }),
      leaveCurrent: switching,
    })
    navigate(`/r/${result.roomId}`, { replace: true })
  }

  return (
    <Screen title={data.roomName} onBack={() => navigate('/start')}>
      <Card withBorder padding="md" ta="center" mb="md">
        <Text fw={600}>Bạn được {data.invitedBy || 'bạn cùng phòng'} mời</Text>
        <Text size="sm" c="dimmed">
          vào phòng <b>{data.roomName}</b>
        </Text>
      </Card>

      <Text size="xs" tt="uppercase" c="dimmed" fw={700} mb="xs">
        Bạn là ai?
      </Text>

      <Radio.Group value={picked} onChange={setPicked}>
        <Stack gap="xs">
          {data.members.map((m) => (
            <Radio.Card
              key={m.membershipId}
              value={m.membershipId}
              withBorder
              p="sm"
              disabled={m.claimed}
              style={m.claimed ? { opacity: 0.5 } : undefined}
            >
              <Group gap="sm" wrap="nowrap">
                <Radio.Indicator disabled={m.claimed} />
                <Avatar name={m.displayName} color="initials" size="sm" />
                <div style={{ flex: 1 }}>
                  <Group gap={6}>
                    <Text size="sm" fw={600}>
                      {m.displayName}
                    </Text>
                    {m.claimed && <IconLock size={12} />}
                  </Group>
                  <Text size="xs" c="dimmed">
                    {m.claimed ? 'đã có người nhận' : `đã mua ${m.purchaseCount} bình`}
                  </Text>
                </div>
              </Group>
            </Radio.Card>
          ))}

          <Radio.Card value="new" withBorder p="sm" style={{ borderStyle: 'dashed' }}>
            <Group gap="sm" wrap="nowrap">
              <Radio.Indicator />
              <Text size="sm" c="dimmed">
                Tôi là người mới, thêm tên tôi
              </Text>
            </Group>
          </Radio.Card>
        </Stack>
      </Radio.Group>

      {isNew && (
        <TextInput
          mt="sm"
          placeholder="Tên của bạn"
          value={newName}
          onChange={(e) => setNewName(e.currentTarget.value)}
        />
      )}

      <Alert mt="md" color="yellow">
        Chọn đúng tên để giữ lịch sử đã có.
      </Alert>

      {claim.isError && <Alert mt="xs" color="red">Chưa nhận được tên này. Thử lại nhé.</Alert>}

      <Button
        fullWidth
        mt="md"
        loading={claim.isPending}
        disabled={!picked || (isNew && !newName.trim())}
        onClick={confirm}
      >
        Xong
      </Button>
    </Screen>
  )
}
