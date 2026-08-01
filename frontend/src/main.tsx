import { MantineProvider } from '@mantine/core'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Route, Routes } from 'react-router'

import '@mantine/core/styles.css'
import './index.css'

import { Shell } from './Shell'
import { CaiDat, LichSu, ThanhVien, TrangChu } from './pages'

const queryClient = new QueryClient()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <MantineProvider defaultColorScheme="auto">
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <Shell>
            <Routes>
              <Route path="/" element={<TrangChu />} />
              <Route path="/lich-su" element={<LichSu />} />
              <Route path="/thanh-vien" element={<ThanhVien />} />
              <Route path="/cai-dat" element={<CaiDat />} />
            </Routes>
          </Shell>
        </BrowserRouter>
      </QueryClientProvider>
    </MantineProvider>
  </StrictMode>,
)
