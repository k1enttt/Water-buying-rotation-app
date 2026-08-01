// Phòng người dùng mở gần nhất, nhớ theo từng máy.
//
// Không lấy được từ server: `rooms.updated` là lúc BẢN GHI PHÒNG bị sửa lần
// cuối, nên ai đó đổi tên phòng là phòng đó nhảy lên đầu danh sách của mọi
// thành viên — kể cả người cả tuần nay chỉ dùng phòng khác. "Tôi mở phòng nào
// gần nhất" là chuyện của máy này, không phải của phòng.

const KEY = 'toiluot:last-room'

export function rememberRoom(id: string) {
  localStorage.setItem(KEY, id)
}

export function rememberedRoom(): string | null {
  return localStorage.getItem(KEY)
}
