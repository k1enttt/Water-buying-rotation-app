package main

import "testing"

func TestCacheControlForStaticPaths(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		// Điểm vào: sai chỗ này là một lần deploy có thể biến mất im lặng.
		{"/sw.js", revalidateCacheControl},
		{"/index.html", revalidateCacheControl},
		{"/manifest.webmanifest", revalidateCacheControl},
		// Đường dẫn của react-router: fallback trả về index.html nên cũng phải hỏi lại.
		{"/r/abc123/settings", revalidateCacheControl},
		{"/", revalidateCacheControl},
		// Tên có băm nội dung, đổi nội dung là đổi luôn tên.
		{"/assets/index-aefl9oaC.js", immutableCacheControl},
		{"assets/index-QAdIRGrG.css", immutableCacheControl},
		// Đừng nhận nhầm một đường dẫn chỉ *chứa* chữ assets ở giữa.
		{"/r/assets/settings", revalidateCacheControl},
	}
	for _, c := range cases {
		if got := cacheControlFor(c.path); got != c.want {
			t.Errorf("cacheControlFor(%q) = %q, muốn %q", c.path, got, c.want)
		}
	}
}
