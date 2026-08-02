import { createTheme, type DefaultMantineColor, type MantineColorsTuple } from '@mantine/core'

/**
 * Bộ màu của app. Bảng tra đầy đủ ở `docs/design-tokens.md`.
 *
 * Hai màu tự khai, mỗi màu 10 sắc độ theo đúng định dạng Mantine đòi. Mã đã chốt
 * nằm ở petrol[9] (#00555a) và amber[4] (#ffc94b) — hai bậc khác nhau, và đó là
 * lý do phải đặt primaryShade bên dưới.
 */
const petrol: MantineColorsTuple = [
  '#f3f6f6', '#d7e5e6', '#b6d8da', '#92cfd3', '#68cad0',
  '#3bc8d1', '#20b6bf', '#119aa2', '#067980', '#00555a',
]

const amber: MantineColorsTuple = [
  '#fbf7ee', '#f7eaca', '#f6dda3', '#f9d379', '#ffc94b',
  '#ffbd24', '#fbb000', '#d49400', '#ac7800', '#855d00',
]

export const theme = createTheme({
  colors: { petrol, amber },
  primaryColor: 'petrol',

  // Mantine tô đặc bằng sắc độ 6 nếu không nói gì, mà sắc độ 6 của petrol là
  // #20b6bf — xanh cyan sáng, không phải màu đã chốt. Nền tối thì ngược lại:
  // #00555a đặt trên nền #242424 chỉ đạt 1.8:1, nút gần như tàng hình, nên phải
  // nhích lên sắc độ 8 (#067980, nổi 3.0:1, chữ trắng 5.2:1).
  primaryShade: { light: 9, dark: 8 },

  // Chọn mực trắng hay đen theo độ sáng của nền. Petrol 0.072 → mực trắng, amber
  // 0.635 → mực đen; ngưỡng mặc định 0.3 xử lý đúng cả hai nên không chỉnh.
  // Không có nó thì badge amber lấy chữ trắng mặc định và tụt xuống 1.5:1.
  autoContrast: true,
})

// primaryShade áp cho MỌI màu chứ không riêng primary, nên đỏ cảnh báo cũng nhảy
// từ red[6] sang red[9] ở nền sáng. Nhận có chủ đích: chữ trắng trên #c92a2a đạt
// 5.5:1 thay vì 3.3:1 của #fa5252, tức vá luôn một lỗi tương phản sẵn có. Chế độ
// tối không đổi vì mặc định của Mantine vốn đã là 8.

declare module '@mantine/core' {
  export interface MantineThemeColorsOverride {
    colors: Record<'petrol' | 'amber' | DefaultMantineColor, MantineColorsTuple>
  }
}
