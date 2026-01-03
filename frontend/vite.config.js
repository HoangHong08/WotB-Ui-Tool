import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import monacoEditorPlugin from 'vite-plugin-monaco-editor'

export default defineConfig({
  plugins: [
    svelte(),
    monacoEditorPlugin.default({ // Lưu ý thêm .default nếu dùng bản mới nhất
      languages: [
        'yaml',      // Bắt buộc: Để sửa file .yaml của game
        'json',      // Quan trọng: Cho các file config
        'xml',       // Quan trọng: Dữ liệu kỹ thuật của Dava Engine
        'cpp',       // Hữu ích: Nếu bạn soi shader hoặc code gfx
        'markdown',  // Để xem các file hướng dẫn ngay trong tool
        'shell'      // Để xem các script .sh
      ]
    })
  ]
})