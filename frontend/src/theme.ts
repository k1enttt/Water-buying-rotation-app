import {
  createTheme,
  virtualColor,
  type DefaultMantineColor,
  type MantineColorsTuple,
} from '@mantine/core'

/**
 * Bộ màu của app. Bảng tra đầy đủ ở `docs/design-tokens.md`.
 *
 * Hai màu tự khai, mỗi màu 10 sắc độ theo đúng định dạng Mantine đòi. Mã đã chốt
 * nằm ở petrol[9] (#00555a) và amber[4] (#ffc94b) — hai bậc khác nhau, và đó là
 * lý do phải đặt primaryShade bên dưới.
 */
const petrolRamp: MantineColorsTuple = [
  '#ebfdfe', '#c1f9fc', '#96f5fb', '#6cf1f9', '#41edf7',
  '#16e9f5', '#09cbd6', '#07a3ac', '#057a81', '#00555a',
]

const amber: MantineColorsTuple = [
  '#fbf7ee', '#f7eaca', '#f6dda3', '#f9d379', '#ffc94b',
  '#ffbd24', '#fbb000', '#d49400', '#ac7800', '#855d00',
]

export const theme = createTheme({
  colors: {
    petrolRamp,
    amber,
    // petrol phải là virtualColor dù hai chế độ dùng chung một thang màu.
    //
    // Lý do nằm ở chỗ Mantine chọn màu mực: với màu thường, resolver gọi
    // parseThemeColor KHÔNG truyền colorScheme, nên mực luôn suy ra từ sắc độ của
    // nền sáng và ra một giá trị tĩnh. Nền sáng là #00555a nên nó chốt mực trắng
    // — rồi đem nguyên mực trắng đó đặt lên #09cbd6 ở nền tối, còn 1.9:1.
    //
    // virtualColor đi nhánh khác: Mantine sinh biến -contrast riêng cho từng chế
    // độ qua getVirtualColorContrast, và hàm này CÓ truyền colorScheme. Nhờ vậy
    // nền sáng ra mực trắng, nền tối ra mực đen.
    petrol: virtualColor({ name: 'petrol', light: 'petrolRamp', dark: 'petrolRamp' }),
  },
  primaryColor: 'petrol',

  // Mantine tô đặc bằng sắc độ 6 nếu không nói gì, mà mã đã chốt nằm ở sắc độ 9.
  // Nền tối thì ngược lại: #00555a đặt trên nền #242424 chỉ nổi 1.8:1, nút gần
  // như tàng hình, nên quay về sắc độ 6 (#09cbd6, nổi 7.8:1, mực đen 9.9:1).
  primaryShade: { light: 9, dark: 6 },

  // Chọn mực trắng hay đen theo độ sáng của nền. Không có nó thì badge amber lấy
  // chữ trắng mặc định và tụt xuống 1.5:1.
  autoContrast: true,
})

// primaryShade áp cho MỌI màu chứ không riêng primary. Hai hệ quả đã xử lý:
//
//   • đỏ tô đặc thành red[9] ở nền sáng (tốt lên: chữ trắng 5.5:1 thay vì 3.3:1)
//     nhưng thành red[6] ở nền tối (xấu đi: 3.3:1). Ba chỗ nút/badge đỏ tô đặc
//     ghim thẳng `red.8` để thoát.
//   • sắc độ 9 của amber là màu nâu, nên mọi chỗ amber KHÔNG tô đặc (chữ Alert,
//     viền outline) đều ra nâu. Không sửa được: vàng không làm chữ trên nền
//     trắng nổi. Thay vào đó tránh để nâu chạm vàng kim — thẻ người tới lượt
//     dùng nền pha loãng thay cho viền, badge chờ xác nhận dùng variant="light".

declare module '@mantine/core' {
  export interface MantineThemeColorsOverride {
    colors: Record<'petrol' | 'petrolRamp' | 'amber' | DefaultMantineColor, MantineColorsTuple>
  }
}
