package main

import "strings"

// Vite đặt băm nội dung vào tên file trong assets/, nên một URL ở đó không bao
// giờ đổi nội dung — cache thoải mái một năm.
const immutableCacheControl = "public, max-age=31536000, immutable"

// Mọi thứ còn lại là "điểm vào" và phải hỏi lại server mỗi lần: sw.js, index.html,
// manifest. no-cache không có nghĩa là cấm lưu, mà là phải xác nhận trước khi
// dùng — server có Last-Modified nên xác nhận thường chỉ tốn một cái 304.
const revalidateCacheControl = "no-cache"

// cacheControlFor chọn header cho một đường dẫn tĩnh.
//
// Có mặt vì thiếu nó thì CDN tự quyết. Cloudflare mặc định cache .js bốn tiếng,
// và nó đã từng giữ một sw.js cũ ở biên trong lúc origin đã có bản mới: trình
// duyệt dò cập nhật thì bỏ qua được cache của chính nó, nhưng không bỏ qua được
// cache của CDN — nên nó nhận lại đúng bản đang chạy và kết luận là không có gì
// mới. Cả một lần deploy biến mất trong im lặng.
func cacheControlFor(path string) string {
	if strings.HasPrefix(strings.TrimPrefix(path, "/"), "assets/") {
		return immutableCacheControl
	}
	return revalidateCacheControl
}
