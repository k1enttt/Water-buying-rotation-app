import { createTheme, type DefaultMantineColor, type MantineColorsTuple } from '@mantine/core'

/**
 * Bộ màu của app — bảng tra đầy đủ ở `docs/design-tokens.md`.
 *
 * Chỉ tự khai đúng một màu. Đỏ, vàng, xám giữ nguyên bảng của Mantine để chúng
 * còn mang đúng nghĩa "lỗi", "để ý", "nghỉ".
 *
 * Mã đã chốt #1e45fc nằm ở sắc độ 6 — đúng chỗ Mantine mặc định tô — nên không
 * cần đặt primaryShade. Đây là điều đáng giữ: primaryShade áp cho MỌI màu, đặt
 * nó là kéo lệch cả đỏ lẫn vàng theo.
 */
const brand: MantineColorsTuple = [
  '#eff1fb', '#d1d7f6', '#b1bdf3', '#90a1f2', '#6c84f3',
  '#4665f7', '#1e45fc', '#032be5', '#0222b4', '#021883',
]

export const theme = createTheme({
  colors: { brand },
  primaryColor: 'brand',

  // Chọn mực trắng hay đen theo độ sáng nền, ngưỡng mặc định 0.3.
  //
  // Brand (0.116) và đỏ (0.271) đều dưới ngưỡng nên vẫn mực trắng như cũ —
  // bật cái này không đổi gì ở chúng. Nó tồn tại vì VÀNG: chip "Chờ xác nhận"
  // tô đặc bằng yellow[6] (0.6), mực trắng ở đó chỉ đạt 1.9:1.
  autoContrast: true,
})

declare module '@mantine/core' {
  export interface MantineThemeColorsOverride {
    colors: Record<'brand' | DefaultMantineColor, MantineColorsTuple>
  }
}
