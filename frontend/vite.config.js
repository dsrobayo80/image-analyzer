import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    // The backend only allows this origin, so fail instead of using another port.
    strictPort: true,
  },
})
