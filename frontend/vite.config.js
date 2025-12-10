import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [], // Add any existing plugins like vue() or @vitejs/plugin-vue
  build: {
    // This is where you configure the output directory (default is 'dist')
    outDir: 'dist',
    // This part is crucial for copying static assets
    assetsDir: 'assets', // Keep assets in the root of outDir if you want
  },
  publicDir: 'public', // This is the key change!
  // Alternatively, if you want specific files copied (less ideal for a whole folder):
  // rollupOptions: {
  //   input: {
  //     main: 'index.html', // Your main entry
  //     // Add paths to your view files here if you want them explicitly processed
  //     // But `publicDir` is better for simple copying.
  //   },
  // },
});