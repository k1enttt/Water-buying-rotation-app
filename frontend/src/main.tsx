import { Center, Loader, MantineProvider } from '@mantine/core'
import { QueryCache, QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Navigate, Outlet, Route, Routes, useLocation } from 'react-router'
import type { ClientResponseError } from 'pocketbase'

import '@mantine/core/styles.css'
import './index.css'

import { HistoryPage } from './HistoryPage'
import { HomePage } from './HomePage'
import { LoginPage } from './LoginPage'
import { MembersPage } from './MembersPage'
import { SettingsPage } from './SettingsPage'
import { UpdatePrompt } from './UpdatePrompt'
import { ClaimPage, CreateRoomPage, StartPage } from './onboarding'
import { pb, useAuthUser } from './pocketbase'
import { useRooms } from './queries'
import { Shell } from './Shell'
import { theme } from './theme'
import { rememberedRoom } from './lastRoom'

const queryClient = new QueryClient({
  queryCache: new QueryCache({
    // Token hết hạn không có sự kiện riêng. Dọn authStore ngay khi server nói 401
    // là đủ: authStore đổi → useAuthUser trả null → RequireAuth đưa về /login.
    // Một cơ chế lo cả hết hạn, bị khoá tài khoản lẫn bị mời khỏi phòng.
    onError: (error) => {
      if ((error as ClientResponseError)?.status === 401) pb.authStore.clear()
    },
  }),
  defaultOptions: {
    queries: {
      staleTime: 10_000,
      // Thử lại một lần cho lỗi mạng, nhưng không thử lại 4xx: server đã nói
      // "không có" hoặc "không được phép" thì hỏi lại cũng thế, chỉ nhân đôi
      // tiếng ồn trong console và làm chậm lúc chuyển hướng.
      retry: (count, error) => {
        const status = (error as ClientResponseError)?.status ?? 0
        if (status >= 400 && status < 500) return false
        return count < 1
      },
    },
  },
})

function Loading() {
  return (
    <Center h="100dvh">
      <Loader />
    </Center>
  )
}

function RequireAuth() {
  const user = useAuthUser()
  const location = useLocation()
  // Giữ đường đang muốn tới để sau khi đăng nhập quay lại đúng chỗ — nhờ vậy
  // link mời /j/K7M2QX hoạt động mà không cần xử lý riêng.
  return user ? <Outlet /> : <Navigate to="/login" replace state={{ from: location.pathname }} />
}

// RoomResolver quyết định đi đâu sau khi đăng nhập: chưa có phòng nào thì vào
// màn bắt đầu, có rồi thì mở lại phòng mình mở gần nhất.
//
// Trước đây lấy rooms[0] theo `-updated`, nhưng đó là lúc BẢN GHI PHÒNG bị sửa
// lần cuối — ai đó đổi tên phòng là phòng đó nhảy lên đầu danh sách của mọi
// thành viên, kể cả người cả tuần nay chỉ dùng phòng khác. Mốc đúng phải theo
// từng máy, nên nó nằm ở localStorage chứ không ở server.
function RoomResolver() {
  const { data: rooms, isPending } = useRooms()
  const location = useLocation()
  if (isPending) return <Loading />
  // Chuyển tiếp lý do bị đá về đây, để màn bắt đầu giải thích được.
  if (!rooms?.length) return <Navigate to="/start" replace state={location.state} />
  // Đối chiếu lại với danh sách: mốc đã nhớ có thể trỏ vào phòng mình đã rời.
  const last = rememberedRoom()
  const target = rooms.find((r) => r.id === last) ?? rooms[0]
  return <Navigate to={`/r/${target.id}`} replace />
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    {/* forceColorScheme thay vì defaultColorScheme="auto": app chỉ có nền sáng.
        Bỏ chế độ tối là bỏ luôn cả một bảng màu thứ hai phải nuôi và kiểm. */}
    <MantineProvider theme={theme} forceColorScheme="light">
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route element={<RequireAuth />}>
              {/* Đăng nhập và onboarding nằm ngoài Shell nên không có thanh tab. */}
              <Route path="/" element={<RoomResolver />} />
              <Route path="/start" element={<StartPage />} />
              <Route path="/create" element={<CreateRoomPage />} />
              <Route path="/j/:code" element={<ClaimPage />} />
              <Route path="/r/:roomId" element={<Shell />}>
                <Route index element={<HomePage />} />
                <Route path="history" element={<HistoryPage />} />
                <Route path="members" element={<MembersPage />} />
                <Route path="settings" element={<SettingsPage />} />
              </Route>
            </Route>
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
          <UpdatePrompt />
        </BrowserRouter>
      </QueryClientProvider>
    </MantineProvider>
  </StrictMode>,
)
